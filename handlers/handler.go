package handlers

import (
	"encoding/json"
	"lifecycle/models"
	"lifecycle/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

var store = utils.NewStore()

func UserCollectionHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetTodo(w, r)
	case http.MethodPost:
		PostTodo(w, r)

	default:
		utils.Error(w, "Not Valid Endpoint", http.StatusBadRequest)

	}
}

func ItemHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPut:
		UpdateTodo(w, r)
	case http.MethodDelete:
		DeleteTodo(w, r)
	default:
		utils.Error(w, "Not Valid Endpoint", http.StatusBadRequest)

	}
}

func GetTodo(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(2 * time.Second):

		// if r.Method != http.MethodGet {
		// 	utils.Error(w, "Not a valid Method", http.StatusBadRequest)
		// 	return
		// }
		// not needed now we are using gorilla mux

		todos := store.GetTodos()

		utils.JSON(w, http.StatusOK, todos)

	case <-r.Context().Done():
		utils.Error(w, "Client Disconnected", http.StatusGatewayTimeout)
	}

}

func PostTodo(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(10 * time.Second):
		// if r.Method != http.MethodPost {
		// 	utils.Error(w, "Not valid ", http.StatusBadRequest)
		// 	return
		// }

		var todo models.Todo

		err := json.NewDecoder(r.Body).Decode(&todo)

		if err != nil {
			utils.Error(w, "Data is not Valid", http.StatusBadRequest)
			return
		}

		addedtodod := store.AddTodo(todo)
		utils.JSON(w, http.StatusCreated, addedtodod)
	case <-r.Context().Done():
		utils.Error(w, "Client Disconnected", http.StatusRequestTimeout)
	}

}

func UpdateTodo(w http.ResponseWriter, r *http.Request) {
	select {
	case <-time.After(2 * time.Second):
		// if r.Method != http.MethodPut {
		// 	utils.Error(w, "not a valid request", http.StatusBadRequest)
		// 	return
		// }

		vars := mux.Vars(r)
		idstr := vars["id"]
		id, err := strconv.Atoi(idstr)

		if err != nil {
			utils.Error(w, "Something wrong with the param id", http.StatusBadRequest)
			return
		}

		var updatedtodo models.Todo

		if err := json.NewDecoder(r.Body).Decode(&updatedtodo); err != nil {
			utils.Error(w, "Invalid Json", http.StatusBadRequest)
			return
		}

		uptodo, ok := store.UpdateTodo(id, updatedtodo)

		if !ok {
			utils.Error(w, "Not found ", http.StatusBadRequest)
			return
		}

		utils.JSON(w, http.StatusOK, uptodo)

	case <-r.Context().Done():
		utils.Error(w, "Client DIsconnected", http.StatusGatewayTimeout)
	}

}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {

	select {
	case <-time.After(2 * time.Second):

		// if r.Method != http.MethodDelete {
		// 	utils.Error(w, "Not a valid Request", http.StatusBadRequest)
		// 	return
		// }

		vars := mux.Vars(r)
		idstr := vars["id"]
		id, err := strconv.Atoi(idstr)

		if err != nil {
			utils.Error(w, "Invalid Param", http.StatusBadRequest)
			return
		}

		todo, exist := store.DeleteTodo(id)

		if !exist {
			utils.Error(w, "Not Found deepak", http.StatusBadRequest)
			return
		}

		utils.JSON(w, http.StatusOK, todo)

	case <-r.Context().Done():
		utils.Error(w, "Client Disconnected", http.StatusGatewayTimeout)
	}

}
