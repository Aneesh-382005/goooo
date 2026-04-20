package handlers

import (
	"errors"
	"encoding/json"
	"net/http"

	"github.com/Aneesh-382005/goooo/api"
	"github.com/Aneesh-382005/goooo/internal/tools"
	"github.com/gorilla/schema"
	log "github.com/sirupsen/logrus"
)

func GetCoinBalance(w http.ResponseWriter, r *http.Request) {
	var params = api.CoinBalanceParams{}
	var decoder *schema.Decoder = schema.NewDecoder()
	var err error

	err = decoder.Decode(&params, r.URL.Query())

	if err != nil {
		log.Error(err)
		api.RequestErrorHandler(w, err)
		return
	}

	var database *tools.DatabaseInterface
	database, err = tools.NewDatabase()

	if err != nil {
		api.InternalErrorHandler(w, err)
		return
	}

	var tokenDetails *tools.CoinDetails
	tokenDetails = (*database).GetUserCoinDetails(params.Username)

	if tokenDetails == nil {
		userErr := errors.New("user not found")
		log.Error(userErr)
		api.RequestErrorHandler(w, userErr)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.CoinBalanceResponse{
		Code:    http.StatusOK,
		Balance: tokenDetails.Coins,
	})
}

