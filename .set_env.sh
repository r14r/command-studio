export ENV_NAME=Go
export ENV_HOME=$PWD
export ENV_REPO=${ENV_REPO:-<MISSING>}
export ENV_VSCODE=CLIs

. venv env        init
. venv vscode     init

. venv go         init go1.27.5.darwin-amd64.tar.gz
