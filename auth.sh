#!/bin/bash

# Script per configurare l'autenticazione Go SDK su GitLab privato
# Utilizzo: ./setup-auth.sh

set -e

echo "========================================"
echo "  Setup Autenticazione Go SDK"
echo "  GitLab: gitlab.ipcei-cis.replyaws.prv"
echo "========================================"
echo ""

# Chiedi username
read -p "Inserisci il tuo username GitLab: " USERNAME

if [ -z "$USERNAME" ]; then
    echo "ERRORE: Username non può essere vuoto"
    exit 1
fi

# Chiedi PAT
read -sp "Inserisci il tuo Personal Access Token (PAT): " PAT
echo ""

if [ -z "$PAT" ]; then
    echo "ERRORE: PAT non può essere vuoto"
    exit 1
fi

echo ""
echo "Configurazione in corso..."
echo ""

# Configura Git credential helper
echo "1. Configurazione Git credential helper..."
git config --global credential.helper store
echo "   [OK] Git credential helper configurato"

# Crea backup di .git-credentials se esiste
if [ -f ~/.git-credentials ]; then
    if grep -q "gitlab.ipcei-cis.replyaws.prv" ~/.git-credentials 2>/dev/null; then
        echo "2. Rimozione credenziali esistenti per GitLab..."
        # Rimuovi la riga esistente per questo GitLab
        grep -v "gitlab.ipcei-cis.replyaws.prv" ~/.git-credentials > ~/.git-credentials.tmp || true
        mv ~/.git-credentials.tmp ~/.git-credentials
        chmod 600 ~/.git-credentials
    fi
fi

# Aggiungi credenziali
echo "3. Aggiunta credenziali Git..."
echo "https://$USERNAME:$PAT@gitlab.ipcei-cis.replyaws.prv" >> ~/.git-credentials
chmod 600 ~/.git-credentials
echo "   [OK] Credenziali Git configurate"

# Configura GOPRIVATE
echo "4. Configurazione GOPRIVATE..."
go env -w GOPRIVATE=gitlab.ipcei-cis.replyaws.prv
echo "   [OK] GOPRIVATE configurato"

# Configura Go per gestire certificati self-signed
echo "5. Configurazione Go per certificati SSL..."
go env -w GONOSUMDB=gitlab.ipcei-cis.replyaws.prv
go env -w GONOPROXY=gitlab.ipcei-cis.replyaws.prv
go env -w GOINSECURE=gitlab.ipcei-cis.replyaws.prv
echo "   [OK] Configurazione SSL Go completata"

# Chiedi se disabilitare SSL verify
echo ""
read -p "Disabilitare la verifica SSL per GitLab? (consigliato se usa certificati self-signed) [s/N]: " DISABLE_SSL

if [[ "$DISABLE_SSL" =~ ^[Ss]$ ]]; then
    git config --global http."https://gitlab.ipcei-cis.replyaws.prv/".sslVerify false
    echo "   [OK] Verifica SSL disabilitata"
fi

# Le configurazioni Go sono già permanenti con 'go env -w'
echo "6. Configurazione Go completata (permanente)"

echo ""
echo "========================================"
echo "  Configurazione completata!"
echo "========================================"
echo ""
echo "Test della configurazione..."
echo ""

# Testa l'accesso
if git ls-remote https://gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs.git &>/dev/null; then
    echo "[OK] Autenticazione funzionante!"
    echo ""
    echo "Puoi ora eseguire:"
    echo "  go get gitlab.ipcei-cis.replyaws.prv/architecture-team/ipcei-observability-sdk-go-logs@latest"
    echo "  go run main.go"
else
    echo "[ERRORE] Test fallito. Verifica le credenziali."
    echo ""
    echo "Troubleshooting:"
    echo "  - Verifica che il PAT sia corretto"
    echo "  - Verifica che il PAT abbia gli scope: read_api, read_repository"
    echo "  - Verifica che il PAT non sia scaduto"
    echo ""
    exit 1
fi


