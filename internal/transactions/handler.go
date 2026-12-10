package transaction

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	account "example.com/fintrack/internal/accounts"
	"example.com/fintrack/internal/httpjson"
	"github.com/google/uuid"
)

type Handler struct {
	transactionStore *Store
	accountStore     *account.Store
}

type errorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

func NewHandler(transactionStore *Store, accountStore *account.Store) *Handler {
	return &Handler{transactionStore: transactionStore, accountStore: accountStore}
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&req)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Invalid transaction request body:" + err.Error(),
		})
		return
	}

	// check if more than one object is given in a single request.
	err = decoder.Decode(&struct{}{})
	if err != io.EOF {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Transaction Request body must contain only one json object",
		})
		return
	}

	// validate the transaction
	req.Normalize()
	transactionValidate := req.ValidateTransaction()
	if transactionValidate != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Transaction validation failed:" + transactionValidate.Error(),
		})
		return
	}

	var openingBalance int64
	//log.Printf("Transaction type income:", TransactionType)

	if req.Type == Transfer {
		sourceAccount, sourceAcccountError := checkTransactionAccountStatus(h, req.SourceAccountID)
		if sourceAcccountError == ErrAccountNotFound {
			httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
				Error: "Source account is not exists in the system",
			})
			return
		}

		if sourceAcccountError == ErrAccountArchived {
			httpjson.SendJSON(w, http.StatusConflict, errorResponse{
				Error: "Source account is archived",
			})
			return
		}

		_, destinationAccountError := checkTransactionAccountStatus(h, req.DestinationAccountID)

		if destinationAccountError == ErrAccountNotFound {
			httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
				Error: "Destination account is not exists in the system",
			})
			return
		}

		if destinationAccountError == ErrAccountArchived {
			httpjson.SendJSON(w, http.StatusConflict, errorResponse{
				Error: "Destination account is archived",
			})
			return
		}

		openingBalance = sourceAccount.OpeningBalance
	}

	// validate the accounts
	if req.Type == Income {
		_, destinationAccountError := checkTransactionAccountStatus(h, req.DestinationAccountID)

		if destinationAccountError == ErrAccountNotFound {
			httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
				Error: "Destination account is not exists in the system",
			})
			return
		}

		if destinationAccountError == ErrAccountArchived {
			httpjson.SendJSON(w, http.StatusConflict, errorResponse{
				Error: "Destination account is archived",
			})
			return
		}

	}

	if req.Type == Expense {
		sourceAccount, sourceAcccountError := checkTransactionAccountStatus(h, req.SourceAccountID)
		if sourceAcccountError == ErrAccountNotFound {
			httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
				Error: "Source account is not exists in the system",
			})
			return
		}

		if sourceAcccountError == ErrAccountArchived {
			httpjson.SendJSON(w, http.StatusConflict, errorResponse{
				Error: "Source account is archived",
			})
			return
		}

		openingBalance = sourceAccount.OpeningBalance

	}

	transaction, transactionErr := h.transactionStore.Create(req, openingBalance)

	if transactionErr != nil {

		if errors.Is(transactionErr, ErrInsufficientFund) {
			httpjson.SendJSON(w, http.StatusConflict, errorResponse{
				Error: "Transaction failed:" + transactionErr.Error(),
			})
			return
		}
		httpjson.SendJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "Transaction failed:" + transactionErr.Error(),
		})
		return

	}

	httpjson.SendJSON(w, http.StatusCreated, transaction)
}

func (h *Handler) GetTransactionList(w http.ResponseWriter, r *http.Request) {
	transactions := h.transactionStore.GetAll()

	httpjson.SendJSON(w, http.StatusOK, transactions)
}

func (h *Handler) GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	_, err := uuid.Parse(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "malformed uuid for the transaction has been provided",
		})
		return
	}

	transaction, found := h.transactionStore.GetByID(id)

	if !found {
		httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
			Error: "Requested transaction has not been found",
		})
		return
	}

	httpjson.SendJSON(w, http.StatusOK, transaction)
}

func (h *Handler) GetAccountBalance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	_, err := uuid.Parse(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "malformed uuid for the account balance has been provided",
		})
		return
	}

	account, found := h.accountStore.GetByID(id)
	if !found {
		httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
			Error: "Requested account is not exists in the system",
		})
		return
	}

	impact, err := h.transactionStore.CalculateAccountImpact(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "Error occured while getting the current balance:" + err.Error(),
		})
		return
	}

	totalBalance, totalBalanceError := h.transactionStore.addSafety(account.OpeningBalance, impact)

	if totalBalanceError != nil {
		httpjson.SendJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "Error occured while calculating total balance:" + totalBalanceError.Error(),
		})
		return
	}

	AccountBalanceResponse := AccountBalanceResponse{
		AccountID:      account.ID,
		Currency:       account.Currency,
		OpeningBalance: account.OpeningBalance,
		CurrentBalance: totalBalance,
	}

	httpjson.SendJSON(w, http.StatusOK, AccountBalanceResponse)

}
func checkTransactionAccountStatus(h *Handler, accountID string) (account.Account, error) {
	account, found := h.accountStore.GetByID(accountID)

	if !found {
		return account, ErrAccountNotFound
	}

	if account.IsArchived {
		return account, ErrAccountArchived
	}

	return account, nil

}
