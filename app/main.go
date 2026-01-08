package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { 
					background-color: white; 
					color: #333; 
					font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
					line-height: 1.6; 
					max-width: 800px; 
					margin: 50px auto; 
					padding: 20px;
				}
				h1 { color: #0078D4; border-bottom: 2px solid #0078D4; padding-bottom: 10px; }
				b { color: #000; }
				.footer { margin-top: 30px; font-size: 0.9em; color: #666; font-style: italic; }
			</style>
		</head>
		<body>
			<h1> Projet Architecture Cloud Sécurisée</h1>
			
			<p><b>À propos de l'auteur :</b><br>
			Mon nom est Francky Relex NDACAYISABA ,étudiant passionné par la cybersécurité et l'administration système, je développe actuellement mes compétences en tant qu'Administrateur Infrastructures Sécurisées. Ce projet témoigne de ma capacité à concevoir des solutions numériques robustes, de la phase de développement jusqu'à la mise en production dans le Cloud.</p>
			
			<p><b>Réalisation du projet & Technologies :</b><br>
			Cette API a été développée en langage <b>Go</b>. L'infrastructure est gérée via <b>Terraform</b> sur <b>Microsoft Azure</b>. L'application est conteneurisée avec <b>Docker (Alpine Linux)</b> pour garantir une sécurité maximale et une empreinte minimale.</p>
			
			<p><b>Objectifs professionnels :</b><br>
			Ce projet démontre ma maîtrise du cycle DevOps et de l'administration Cloud pour appuyer mes recherches de <b>stage et d'alternance</b>. C'est un cas pratique concret qui vient renforcer mon CV et valider mes compétences techniques auprès des recruteurs.</p>
			
			<div class="footer">
				Dépôt d'infrastructure géré par Terraform | Hébergé sur Azure App Service (Plan F1 Free)
			</div>
		</body>
		</html>
	`)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
