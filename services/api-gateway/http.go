package main

import (
	"encoding/json"
	"log"
	"net/http"
	"ride-sharing/services/api-gateway/grpc_clients"
	"ride-sharing/shared/contracts"
)

func handleTripStart(w http.ResponseWriter, r *http.Request) {
	var reqBody startTripRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Failed to parse JSON data.", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	if reqBody.UserID == "" {
		http.Error(w, "User ID is Required", http.StatusBadRequest)
		return
	}
	if reqBody.RideFareID == "" {
		http.Error(w, "Ride Fare ID is Required", http.StatusBadRequest)
		return
	}

	tripService, err := grpc_clients.NewTripServiceClient()

	if err != nil {
		log.Fatal(err)
	}

	defer tripService.Close()

	tripStart, err := tripService.Client.StartTrip(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to Start Trip: %v", err)
		http.Error(w, "Failed to Start Trip", http.StatusInternalServerError)
		return
	}

	res := contracts.APIResponse{Data: tripStart}

	writeJSON(w, http.StatusCreated, res)
}

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	var reqBody previewTripRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Failed to parse JSON data.", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	//validation
	if reqBody.UserID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)

		return
	}

	tripService, err := grpc_clients.NewTripServiceClient()

	if err != nil {
		log.Fatal(err)
	}

	defer tripService.Close()

	tripPreview, err := tripService.Client.PreviewTrip(r.Context(), reqBody.toProto())
	if err != nil {
		log.Printf("Failed to preview a trip: %v", err)
		http.Error(w, "Failed to preview trip", http.StatusInternalServerError)
		return
	}

	res := contracts.APIResponse{Data: tripPreview}

	writeJSON(w, http.StatusCreated, res)
}
