package slogger

import (
	"fmt"
	"go/ast"
	"go/types"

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
		// 1. inspect.Analyzerによって行われた前処理の結果は、(前処理の結果)として、分析パスのResultOfフィールドに格納される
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
	//  pass.ResultOfのmapの中から、
	//  inspect.Analyzerをkeyにして取り出す
	//  (ただしany型になってしまっているので型キャスト必須)
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// slog.handlerの型情報を取得する
	var slogHandlerInterface *types.Interface
	for _, p := range pass.Pkg.Imports() {
		if p.Path() == "log/slog" {
			obj := p.Scope().Lookup("Handler")
			if iface, ok := obj.Type().Underlying().(*types.Interface); ok {
				slogHandlerInterface = iface
				break
			}
		}
	}
	if slogHandlerInterface == nil {
		fmt.Println("slog.Handler interface not found")
		return nil, nil
	}

	// slog.Handler.WithAttrsメソッドの方情報を取得
	var (
		withAttrFunc  *types.Func
		withGroupFunc *types.Func
	)
	for m := range slogHandlerInterface.Methods() {
		switch m.Name() {
		case "WithAttrs":
			withAttrFunc = m
		case "WithGroup":
			withGroupFunc = m
		}
	}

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

		// 型チェックのやり方など
		// DefsフィールドかUsesフィールドどちらかから、ast.Identに対応する型オブジェクトを取得する
		// ident, ok := n.(*ast.Ident)
		// if !ok {
		// 	return
		// }
		// obj := pass.TypesInfo.ObjectOf(ident)
		// typ := obj.Type()

		// 実際にslog.handlerの実装不備検知をする
		ts, ok := n.(*ast.TypeSpec)
		if !ok {
			return
		}
		tsIdent := ts.Name

		// 型オブジェクトを取得
		obj := pass.TypesInfo.ObjectOf(tsIdent)
		if obj == nil {
			return
		}
		typ := obj.Type()
		pointerTyp := types.NewPointer(typ)

		// slogを実装しているか確認
		if !types.Implements(typ, slogHandlerInterface) && !types.Implements(pointerTyp, slogHandlerInterface) {
			return
		}
		// fmt.Printf("%s implements slog.Handler\n", tsIdent.Name)

		// 自作ハンドラが slog.Handler.WithAttrsメソッド&WIthGroupもと同名、同シグネチャのメソッドを持っているか確認
		namedTyp, _ := typ.(*types.Named)
		var hasWithAttrsMethod bool
		for m := range namedTyp.Methods() {
			if m.Name() == "WithAttrs" && types.Identical(m.Signature(), withAttrFunc.Signature()) {
				hasWithAttrsMethod = true
				break
			}
		}

		var hasWithGroupMethod bool
		for m := range namedTyp.Methods() {
			if m.Name() == "WithGroup" && types.Identical(m.Signature(), withGroupFunc.Signature()) {
				hasWithGroupMethod = true
				break
			}
		}

		// アラートを報告
		if !hasWithAttrsMethod {
			pass.Reportf(n.Pos(), "%s implements slog.Handler but does not implement WithAttrs method", tsIdent.Name)
		}
		if !hasWithGroupMethod {
			pass.Reportf(n.Pos(), "%s implements slog.Handler but does not implement WithGroup method", tsIdent.Name)
		}
	})

	return nil, nil
}
