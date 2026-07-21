package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

func getSymbolMap() (map[string]string, error) {
	var symbolMap *map[string]string
	rawSymbolMap, err := os.ReadFile("symbol-map.json")

	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(rawSymbolMap, &symbolMap); err != nil {
		return nil, err
	}

	return *symbolMap, nil
}

func reverseSymbolMap(symbolMap map[string]string) map[string]string {
	reversed := map[string]string{}

	for key, value := range symbolMap {
		reversed[value] = key
	}

	return reversed
}

func encodeText(text string) (string, error) {
	var encodedCharacters []string
	symbolMap, err := getSymbolMap()

	if err != nil {
		return "", err
	}

	for _, character := range strings.ToLower(text) {
		morseCodeEquivalentCharacter, found := symbolMap[string(character)]

		if !found {
			return "", fmt.Errorf("Cannot convert character \"%c\" to morse code symbol", character)
		}

		encodedCharacters = append(encodedCharacters, morseCodeEquivalentCharacter)
	}

	return strings.Join(encodedCharacters, " "), nil
}

func decodeMorseCode(morseCode string) (string, error) {
	var decodedSegments []string
	unmodifiedSymbolMap, err := getSymbolMap()

	if err != nil {
		return "", err
	}

	var symbolMap map[string]string = reverseSymbolMap(unmodifiedSymbolMap)

	for _, segment := range strings.Split(morseCode, " ") {
		asciiEquivalentCharacter, found := symbolMap[string(segment)]

		if !found {
			return "", fmt.Errorf("Cannot convert morse code segment \"%s\" to ASCII character", segment)
		}

		decodedSegments = append(decodedSegments, asciiEquivalentCharacter)
	}

	return strings.ToUpper(strings.Join(decodedSegments, "")), nil
}

func main() {
	var encodingFlagPointer *bool = flag.Bool("encode", false, "Convert text to morse code")
	var decodingFlagPointer *bool = flag.Bool("decode", false, "Convert morse code to text")

	flag.Parse()

	var content string = strings.Join(flag.Args(), " ")

	if *encodingFlagPointer {
		morseCode, errorFound := encodeText(content)

		if errorFound != nil {
			fmt.Fprint(os.Stderr, "Encoding failed: ", errorFound)

			os.Exit(1)
		}

		fmt.Println(morseCode)
	} else if *decodingFlagPointer {
		text, errorFound := decodeMorseCode(content)

		if errorFound != nil {
			fmt.Fprint(os.Stderr, "Decoding failed: ", errorFound)

			os.Exit(1)
		}

		fmt.Println(text)
	}
}
