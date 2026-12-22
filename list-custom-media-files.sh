#!/usr/bin/env bash
# TODO: Validate
# Ask a few questions, then list every file under a folder, one per line, in a text
# file for importing as custom media into Stream Channeler.
#
# Run it from the folder to list, such as the TV Shows folder on a seedbox:
#
#   cd "/downloads/rtorrent/TV Shows"
#   bash list-custom-media-files.sh
#
# Each line is the prefix followed by the file's path relative to the folder, such as
# https://example.usbx.me/downloads/rtorrent/TV Shows/Show (2026)/Season 1/Show.S01E01.mkv

set -euo pipefail

default_video_extensions="mkv mp4 avi m4v mov webm ts"

# TODO: Validate
# Print a question with a default answer and store the answer in the named variable.
# `read -e` allows tab completion of paths.
ask_with_default() {
    local question="$1"
    local default_answer="$2"
    local answer_variable_name="$3"
    local typed_answer
    if [[ -n "$default_answer" ]]; then
        read -e -r -p "$question [$default_answer]: " typed_answer
    else
        read -e -r -p "$question: " typed_answer
    fi
    printf -v "$answer_variable_name" '%s' "${typed_answer:-$default_answer}"
}

# TODO: Validate
# Print the text with every byte percent-encoded except the characters a browser leaves
# as they are in a URL path, so an encoded line matches a link copied from the
# browser, such as Show!%20(2026).
url_encode_path() {
    local text="$1"
    local encoded_text=""
    local character
    local index
    # The C locale makes each index one byte, so multi-byte characters such as ’ are
    # encoded byte by byte, as a browser does.
    local LC_ALL=C
    for ((index = 0; index < ${#text}; index++)); do
        character="${text:index:1}"
        case "$character" in
            [a-zA-Z0-9.~_/!\(\)\'*-]) encoded_text+="$character" ;;
            *) encoded_text+=$(printf '%%%02X' "'$character") ;;
        esac
    done
    printf '%s' "$encoded_text"
}

# TODO: Validate
# Print the path of every file under the current folder, relative to it, one per line.
# Hidden files and files in hidden folders are left out, and so is the output file.
list_relative_file_paths() {
    local output_file_name="$1"
    shift
    local allowed_extensions=("$@")
    local find_name_tests=()
    local extension
    for extension in "${allowed_extensions[@]}"; do
        if ((${#find_name_tests[@]} > 0)); then
            find_name_tests+=(-o)
        fi
        find_name_tests+=(-iname "*.${extension#.}")
    done
    if ((${#find_name_tests[@]} > 0)); then
        find . -type f -not -path '*/.*' \( "${find_name_tests[@]}" \) -print
    else
        find . -type f -not -path '*/.*' -print
    fi | sed 's|^\./||' | grep -v -x -F -- "$output_file_name" | sort -V || true
}

# TODO: Validate
main() {
    local folder_to_list
    local prefix
    local should_url_encode
    local extensions_answer
    local output_file_name

    echo "Stream Channeler custom media lister"
    echo
    ask_with_default "Folder to list" "$PWD" folder_to_list
    folder_to_list="${folder_to_list/#\~/$HOME}"
    if [[ ! -d "$folder_to_list" ]]; then
        echo "$folder_to_list is not a folder." >&2
        exit 1
    fi
    cd "$folder_to_list"

    echo
    echo "The prefix is added to the start of every line, such as the URL this folder"
    echo "is served at. End it with / when it is a folder."
    ask_with_default "Prefix (leave empty for none)" "" prefix

    echo
    echo "URL encoding writes a space as %20, like a link copied from the browser."
    echo "The prefix is written as you typed it."
    ask_with_default "URL encode the file paths? (y/n)" "n" should_url_encode

    echo
    echo "Type the extensions to list, separated by spaces, or 'all' for every file."
    ask_with_default "Extensions" "$default_video_extensions" extensions_answer

    echo
    ask_with_default "Output file" "files.txt" output_file_name

    local allowed_extensions=()
    if [[ "${extensions_answer,,}" != "all" ]]; then
        read -r -a allowed_extensions <<<"$extensions_answer"
    fi

    local relative_file_paths=()
    mapfile -t relative_file_paths < <(
        list_relative_file_paths "$output_file_name" "${allowed_extensions[@]}"
    )

    local relative_file_path
    {
        for relative_file_path in "${relative_file_paths[@]}"; do
            if [[ "${should_url_encode,,}" == y* ]]; then
                printf '%s%s\n' "$prefix" "$(url_encode_path "$relative_file_path")"
            else
                printf '%s%s\n' "$prefix" "$relative_file_path"
            fi
        done
    } >"$output_file_name"

    echo
    echo "Wrote ${#relative_file_paths[@]} files to $PWD/$output_file_name"
}

main "$@"
