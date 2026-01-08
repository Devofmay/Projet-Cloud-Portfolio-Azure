# 1. Création du groupe de ressources
resource "azurerm_resource_group" "rg" {
  name     = "rg-projet-cloud-1"
  location = "West Europe"
}

# 2. Générateur d'ID unique (pour éviter les doublons de noms sur Azure)
resource "random_string" "id" {
  length  = 6
  special = false
  upper   = false
}

# 3. Plan de service (F1 = Gratuit)
resource "azurerm_service_plan" "plan" {
  name                = "plan-architecte-cloud"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  os_type             = "Linux"
  sku_name            = "F1"
}

# 4. Le Registre Docker (ACR) - Version Basic pour ton budget
resource "azurerm_container_registry" "acr" {
  # Correction ici : utilisation de random_string.id au lieu de suffix
  name                = "acrprojetcloud${random_string.id.result}"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_resource_group.rg.location
  sku                 = "Basic" 
  admin_enabled       = true
}

# 5. La Web App (Hébergement de ton Docker)
resource "azurerm_linux_web_app" "webapp" {
  name                = "app-architecte-cloud-${random_string.id.result}"
  resource_group_name = azurerm_resource_group.rg.name
  location            = azurerm_service_plan.plan.location
  service_plan_id     = azurerm_service_plan.plan.id

  site_config {
    always_on = false # Obligatoire pour le plan gratuit
  }

  # Sécurité DevSecOps : On force le HTTPS
  https_only = true
}