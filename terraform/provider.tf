terraform {
  required_providers {
    azurerm = { 
      source  = "hashicorp/azurerm"
      version = "~> 3.0"
    }
    random = { # Ajoute celui-ci car tu utilises "random_string" dans main.tf
      source  = "hashicorp/random"
      version = "~> 3.0"
    }
  }
}

provider "azurerm" {
  features {}
}