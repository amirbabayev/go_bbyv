package satellite

import "errors"

type Node struct {
	Value string
	Left  *Node
	Right *Node
}

func TreeFromTraversals(preorder, inorder []string) (*Node, error) {
	if len(preorder) != len(inorder) {
        return nil, errors.New("traversals must have the same length")
    }
    	if len (preorder) == 0 {
            return nil, nil
        }
    	if hasDuplicates(preorder) || hasDuplicates(inorder) {
            return nil, errors.New("traversals must contain unique items")
        }
    inorderMap := make(map[string]int, len(inorder))
    for i, val := range inorder {
        inorderMap[val] = i
    }
	var build func(pre []string, in []string ) (*Node, error)
    build = func(pre []string, in []string ) (*Node, error) {
    	if len(pre) == 0 {
            return nil, nil
        }
        	rootVal := pre[0]
        	_, exists := inorderMap[rootVal]
        	if !exists {
                return nil, errors.New("traversals must have the same elements")
            }
        relRootIndex := -1
        for i, v := range in {
            if v == rootVal {
                relRootIndex = i
                break
            }
        }
        if relRootIndex == -1 {
            return nil, errors.New("traversals must have the same elements")
        }
        leftIn := in[:relRootIndex]
        rightIn := in[relRootIndex+1:]

        leftSize := len(leftIn)
        if len(pre) < 1+leftSize {
            return nil, errors.New("traversals must have the same elements")
        }
        
        leftPre := pre[1 : 1+leftSize]
        rightPre := pre[ 1+leftSize:]

        leftNode, err := build(leftPre, leftIn)
        if err != nil {
            return nil, err
        }

        rightNode, err := build(rightPre, rightIn)
        if err != nil {
            return nil, err
        }

        return &Node{
            Value: rootVal,
            Left: leftNode,
            Right: rightNode,
        }, nil
    }
    return build(preorder, inorder)
}
	func hasDuplicates(items []string) bool {
        seen := make(map[string]bool, len(items))
        for _, item := range items {
            if seen[item] {
                return true
            }
            seen[item] = true
        }
        	return false 
    }
                                    

