package account

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"example.com/fintrack/internal/httpjson"
	"github.com/google/uuid"
)

type Handler struct {
	store *Store
}

type errorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details,omitempty"`
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req CreateAccountRequest

	// check if the request is having the required data types.
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&req)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Invalid request body:" + err.Error(),
		})
		return
	}

	// check if more than one object is given in a single request and block the request.
	err = decoder.Decode(&struct{}{})
	if err != io.EOF {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "request body must contain only one JSON object",
		})
		return
	}

	// check the values
	dataValidate := req.ValidateAccountCreate()
	if len(dataValidate) > 0 {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "Validation failed:",
			Details: dataValidate,
		})
		return
	}

	//create a account
	account := h.store.Create(req)

	// send the account back to response
	httpjson.SendJSON(w, http.StatusCreated, account)

}

func (h *Handler) GetAccountList(w http.ResponseWriter, r *http.Request) {
	accounts := h.store.GetAll()

	httpjson.SendJSON(w, http.StatusOK, accounts)
}

func (h *Handler) GetAccountByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	_, err := uuid.Parse(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "malformed uuid has been provided",
		})
		return
	}

	account, found := h.store.GetByID(id)

	if !found {
		httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
			Error: "account not found",
		})
		return
	}

	httpjson.SendJSON(w, http.StatusOK, account)
}

func (h *Handler) UpdateAccount(w http.ResponseWriter, r *http.Request) {
	var req UpdateAccountRequest

	id := r.PathValue("id")

	_, err := uuid.Parse(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "malformed uuid has been provided",
		})
		return
	}

	// account, found := h.store.GetByID(id)

	// if !found {
	// 	httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
	// 		Error: "account not found",
	// 	})
	// 	return
	// }

	// if account.IsArchived {
	// 	httpjson.SendJSON(w, http.StatusConflict, errorResponse{
	// 		Error: "account has already archived",
	// 	})
	// 	return
	// }

	// check if the request is having the required data types.

	// check the name for null value
	var raw json.RawMessage

	decoder := json.NewDecoder(r.Body)

	//decoder.DisallowUnknownFields()

	rawErr := decoder.Decode(&raw)

	if rawErr != nil {
		if errors.Is(rawErr, io.EOF) {
			httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
				Error: "request body is required",
			})
			return
		}

		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Decoder error" + rawErr.Error(),
		})

		return
	}

	// check if more than one object is given in a single request and block the request.
	requestBodyErr := decoder.Decode(&struct{}{})
	if requestBodyErr != io.EOF {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "request body must contain only one JSON object",
		})
		return
	}

	var fields map[string]json.RawMessage

	fieldErr := json.Unmarshal(raw, &fields)

	if fieldErr != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Invalid json request body",
		})
		return
	}

	// Reject top-level JSON null
	if fields == nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "request body must be a JSON object",
		})
		return
	}

	if value, exists := fields["name"]; exists {
		if string(value) == "null" {
			httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
				Error: "Name can not be null",
			})
			return
		}
	}

	if value, exists := fields["type"]; exists {
		if string(value) == "null" {
			httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
				Error: "Type can not be null",
			})
			return
		}
	}

	//decordeErr := decoder.Decode(&req)
	// decordeErr := json.Unmarshal(raw, &req)
	// if decordeErr != nil {
	// 	httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
	// 		Error: "Marshaling failed body:" + decordeErr.Error(),
	// 	})
	// 	return
	// }

	// decode the json for the final passing
	newDecoder := json.NewDecoder(bytes.NewReader(raw))
	newDecoder.DisallowUnknownFields()

	newDecordeErr := newDecoder.Decode(&req)

	if newDecordeErr != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "Invalid request body:" + newDecordeErr.Error(),
		})
		return
	}

	// check the values
	dataValidate := req.ValidateAccountUpdate()
	if len(dataValidate) > 0 {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error:   "Validation failed:",
			Details: dataValidate,
		})
		return
	}

	//update a account
	updatedAccount, updateAccountErr := h.store.Update(id, req)

	if updateAccountErr == nil {
		// send the account back to response
		httpjson.SendJSON(w, http.StatusOK, updatedAccount)
		return
	} else if updateAccountErr == ErrAccountArchived {
		httpjson.SendJSON(w, http.StatusConflict, errorResponse{
			Error: "account has already archived",
		})
		return
	} else if updateAccountErr == ErrAccountNotFound {
		httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
			Error: "account is not found",
		})
		return
	} else {
		httpjson.SendJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "Error occured:" + updateAccountErr.Error(),
		})
		return
	}

}

func (h *Handler) ArchiveAccount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	_, err := uuid.Parse(id)

	if err != nil {
		httpjson.SendJSON(w, http.StatusBadRequest, errorResponse{
			Error: "malformed uuid has been provided",
		})
		return
	}

	archiveAccountErr := h.store.Archive(id)

	switch archiveAccountErr {
	case nil:
		w.WriteHeader(http.StatusNoContent)
	case ErrAccountNotFound:
		httpjson.SendJSON(w, http.StatusNotFound, errorResponse{
			Error: "Account is not found",
		})
	case ErrAccountArchived:
		httpjson.SendJSON(w, http.StatusConflict, errorResponse{
			Error: "Account has already archived",
		})
	default:
		httpjson.SendJSON(w, http.StatusInternalServerError, errorResponse{
			Error: "Error occured:" + archiveAccountErr.Error(),
		})

	}

}
