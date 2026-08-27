package main

import (
	"lab-instrument-calibration/internal/lab"
	_ "lab-instrument-calibration/internal/lab/catalog"
	_ "lab-instrument-calibration/internal/lab/maintenance"
	_ "lab-instrument-calibration/internal/lab/planning"
	"log"
	"net/http"
)

func main() { log.Fatal(http.ListenAndServe("127.0.0.1:18094", lab.NewService().Handler())) }
