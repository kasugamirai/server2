#!/bin/bash
#!/bin/zsh

# swap for shell lint, for it does not support zsh now

# install gum yq:
# go install github.com/charmbracelet/gum@latest
# go install github.com/mikefarah/yq/v4@latest
# go install github.com/ogen-go/ogen/cmd/ogen@latest

function env_check() {
    if ! command -v ogen >/dev/null; then
        echo "ogen not found, please install with 'go install github.com/ogen-go/ogen/cmd/ogen@latest'"
        exit 1
    fi
    if ! command -v gum >/dev/null; then
        echo "gum not found, please install with 'go install github.com/charmbracelet/gum@latest'"
        exit 1
    fi
    if ! command -v yq >/dev/null; then
        echo "yq not found, please install with 'go install github.com/mikefarah/yq/v4@latest' first"
        exit 1
    fi
    echo "shell env is ready."
}

function choose_target() {
    local target
    target=$(gum choose "a" "b" "c")
    echo "$target"
}

function input_version() {
    local version
    version=$(
        gum input \
            --header='please input a version for this spec. eg: v1' \
            --placeholder="v1" \
            --value="v1"
    )
    echo "$version"
}

function graphql_code_gen() {
    gum spin --show-output --spinner dot --title "Generating GraphQL Code..." \
        -- go run github.com/99designs/gqlgen@v0.17.34 generate . &&
        echo "code gen ok" || echo 'code gen failed'
}

function ogen_ogm_code_gen() {
    gum spin --show-output --spinner dot --title "Running ogen ogm for room..." \
        -- go run cmd/ogen/ogm.go -s room &&
        echo "ogen ogm code gen ok" || echo 'ogen ogm code gen failed'
}

function ogen_ogm_code_gen_vip_version() {
    gum spin --show-output --spinner dot --title "Running ogen ogm ..." \
        -- go run cmd/ogen/ogm.go -s vp &&
        echo "ogen ogm code gen ok" || echo 'ogen ogm code gen failed'
}

function entgo_code_gen() {
    local target=$1
    gum spin --show-output --spinner dot --title "Generating entgo Code..." \
        -- go run cmd/gen/main.go "${target}" &&
        echo "code gen ok" || echo 'code gen failed'
}

function main() {
    gum format <<EOF
# 代码生成工具
## Usage
* 按照提示进行即可.
EOF
    if [[ $# -eq 0 ]]; then
        action=$(gum choose \
            "entgo code gen eve" \
            "entgo code gen core" \
            "entgo code gen chat" \
            "GraphQL code gen" \
            "Run ogen ogm for chat" \
            "Run ogen ogm for vip & version" \
            "quit")
    else
        action="entgo code gen"
    fi

    case $action in
        "GraphQL code gen")
            graphql_code_gen
            ;;
        "entgo code gen core")
            entgo_code_gen "core"
            ;;
        "entgo code gen eve")
            entgo_code_gen "eve"
            ;;
        "entgo code gen chat")
            entgo_code_gen "chat"
            ;;
        "Run ogen ogm for chat")
            ogen_ogm_code_gen
            ;;
        "Run ogen ogm for vip & version" )
            ogen_ogm_code_gen_vip_version
            ;;
        "quit")
            exit
            ;;
        *)
            echo 'never here, please check source'
            ;;
    esac
}

env_check
main "$@"
