package main

import (
	"fmt"
	"net/http"
)

func handlerFunc(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "<h1>BLACK HOLES DO NOT EXIST FOR THE ANTI-GRAVITY EFFECT OF THE FIFTH FORCE.</h1><h2>UNIFIED FIELD THEORY BETWEEN THE FIFTH FORCE AND THE GRAVITATIONAL FORCE.</h2><p>See the research paper clicking on the following link: https://doi.org/10.21275/SR22711101434 <a href='//doi.org/10.21275/SR22711101434'> CLICK HERE TO SEE RESEARCH PAPERS </a></p>")

}

func main() {
	http.HandleFunc("/", handlerFunc)
	http.ListenAndServe(":3000", nil)

}
