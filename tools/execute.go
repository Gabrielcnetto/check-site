package tools

import (
	"fmt"
	"netto/list"
	"netto/models"
	"sync"
)

var mu sync.Mutex     // pra fazer o lock quando enviar os dados
var wg sync.WaitGroup // para começar e parar os gorountines e falar quantos gorountines usar

func Execute() {
	totalItems := len(list.ListUrls)
	wg.Add(totalItems)

	sucessResponses := make(chan string, totalItems)
	errorResponses := make(chan string, totalItems)
	for _, item := range list.ListUrls {
		go func(item models.Url) {
			defer wg.Done()

			response, err := GetUrlStatus(item.Url)
			if err != nil {
				fmt.Println("Houve um erro:", err.Error())
			}
			if response.status == 200 {
				fmt.Println("URL com sucesso:", response.Url)
				sucessResponses <- response.Url
			} else {
				fmt.Println("Url com erro:", response.Url)
				errorResponses <- response.Url
			}
		}(item)
	}

	wg.Wait()
	close(sucessResponses)
	close(errorResponses)
	var successList []string
	var errorList []string
	for s := range sucessResponses {
		successList = append(successList, s)
	}
	for s := range errorResponses {
		errorList = append(errorList, s)
	}
	fmt.Println(len(successList))
	fmt.Println(len(errorList))
}
