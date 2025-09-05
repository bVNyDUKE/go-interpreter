package evaluator

import (
	"monkey/ast"
	"monkey/object"
)

var (
	TRUE  = &object.Boolean{Value: true}
	FALSE = &object.Boolean{Value: false}
	NULL  = &object.Null{}
)

func Eval(node ast.Node) object.Object {
	switch node := node.(type) {
	case *ast.Program:
		return evalStatements(node.Statements)
	case *ast.ExpressionStatement:
		return Eval(node.Expression)
	case *ast.IntegerLiteral:
		return &object.Integer{Value: node.Value}
	case *ast.Boolean:
		return nativeBoolObject(node.Value)
	}
	return nil
}

func nativeBoolObject(val bool) *object.Boolean {
	if val {
		return TRUE
	}
	return FALSE
}

func evalStatements(sts []ast.Statement) object.Object {
	var result object.Object

	for _, st := range sts {
		result = Eval(st)
	}

	return result
}
