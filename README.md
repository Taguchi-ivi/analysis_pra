## Hi!

このレポジトリは、Goの静的解析勉強用レポジトリです。

これの勉強ようレポジトリと思ってもらえれば幸いです。
https://zenn.dev/hsaki/books/golang-static-analysis


### skeleton
```bash
$ go install github.com/gostaticanalysis/skeleton/v2@latest
```

### 重要用語
- skeleton(雛形作成)
- 抽象構文木(AST)
  - プログラムのソースコードをコンピュータが理解し処理するための構造化されたものに変換する表現
- go/ast -> 構文解析
- go/types 型を解析(構文解析だけでは不可能。int + stringみたいな時に構文があっているが型が違うというケースに対応できるのがこれ)
- スコープ
  - 型情報には、その型名がどの範囲で有効なのかを示すスコープという概念がある。
  - 他のパッケージから型情報を取得する場合や、ビルトイン、組み込みからの型情報を取得する際に考えないといけない
- Analyzer
  - Goのソースコードを静的解析するためのモジュールのことを指す。
  - 静的解析ツールをskeletonのフレームワークで作成するということは、自分たちがやりたい解析処理を行うAnalyzerモジュールを作るということ

### 便利ツールなど
- [GoAst Viewer](https://yuroyoro.github.io/goast-viewer/)

### 参考
- [静的解析とコード生成](https://docs.google.com/presentation/d/1I4pHnzV2dFOMbRcpA-XD0TaLcX6PBKpls6WxGHoMjOg/edit?slide=id.g80ffbfd5e3_0_168#slide=id.g80ffbfd5e3_0_168)