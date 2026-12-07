package transaction

import (
	"encoding/json"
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

	//log.Printf("Transaction type income:", TransactionType)

	if req.Type == Transfer {
		sourceAcccountError := checkTransactionAccountStatus(h, req.SourceAccountID)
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

		destinationAccountError := checkTransactionAccountStatus(h, req.DestinationAccountID)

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

	// validate the accounts
	if req.Type == Income {
		destinationAccountError := checkTransactionAccountStatus(h, req.DestinationAccountID)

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
		sourceAcccountError := checkTransactionAccountStatus(h, req.SourceAccountID)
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

	}

	transaction := h.transactionStore.Create(req)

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

func checkTransactionAccountStatus(h *Handler, accountID string) error {
	account, found := h.accountStore.GetByID(accountID)

	if !found {
		return ErrAccountNotFound
	}

	if account.IsArchived {
		return ErrAccountArchived
	}

	return nil

}
