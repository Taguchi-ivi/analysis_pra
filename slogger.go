package slogger

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const doc = "slogger is ..."

// Analyzer is ...
var Analyzer = &analysis.Analyzer{
	Name: "slogger",
	Doc:  doc,
	Run:  run,
	Requires: []*analysis.Analyzer{
		inspect.Analyzer,
	},
}

/*
note: やること下記
ASTを走査して、解析対象となるノードを見つける
ノードの情報を使って、自分たちのルールに沿ったソースコードになっているかどうかチェック
ルールに沿っていない場合にはpass.Reportfメソッドを用いてレポート

inspect.Preorder関数(skeletonによって生成されたデフォルトはこれ)
ASTを深さ優先で走査するための関数

inspect.PreorderSeq関数
inspect.Preorderをイテレーターで書き換えたやつ

inspect.Nodes関数
深さ優先で走査。 違いは深掘りしようとしているか、浅い親階層に戻ろうとしているかを判定するboolの情報が得られる

inspect.WithStack関数
深さ優先で走査。 走査中のノードの親ノードをスタックに積んでいく
*/

func run(pass *analysis.Pass) (any, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// ここでPreorderの第一引数を設定。走査対象となるノードの種類をフィルタリングする
	// 今回は自作の型定義のみ取り出すフィルターを定義
	nodeFilter := []ast.Node{
		// (*ast.Ident)(nil),
		(*ast.TypeSpec)(nil),
	}

	// ASTを走査して、解析対象となるノードを見つける
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		// ASTノードnを解析して、自分たちがツールでチェックしたいルールに則しているかチェック

		// switch n := n.(type) {
		// case *ast.Ident:
		// 	if n.Name == "gopher" {
		// 		pass.Reportf(n.Pos(), "identifier is gopher")
		// 	}
		// }
		// ast.Print(pass.Fset, n) // これでノードの内容を確認できる
		// fmt.Println("--------------------------------")

		// ルールに沿ってない場所を見つけたらレポート
		// pass.Reportf(n.Pos(), "identifier is %s", n.(*ast.Ident).Name) // ここでノードの名前を報告する

		// ここから作成
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return
		}

		// 自作の型定義を検知できたらその型名をprintしてみる
		fmt.Println("TypeSpec:", ts.Name.Name)
	})

	return nil, nil
}
