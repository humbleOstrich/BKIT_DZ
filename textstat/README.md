# textstat

Параллельный анализатор текстовых файлов на Go (версия 1.22 или новее).

    go test ./...
    go build
    ./textstat -top 5 testdata/go.txt testdata/types.txt

В Windows: .\textstat.exe testdata\go.txt testdata\types.txt

Параметры: -top N, -workers N, -format table|json.
