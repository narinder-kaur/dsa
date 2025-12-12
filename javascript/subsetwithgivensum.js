console.log(FindSubsetWithGivenSum([1, 2], 2))

function FindSubsetWithGivenSum(arr, sum) {
    result = []
    SubsetWithGivenSum(0, [],arr, sum, result)
    return result
}

function SubsetWithGivenSum(index, currentArr, arr, targetSum, result) {
    if (index == arr.length-1) {
        if (targetSum == 0) {
            result.push(currentArr)
        }
        return result
    }
    let result1
    if (arr[index] <= targetSum) {
        currentArr.push(arr[index])
        result1 = SubsetWithGivenSum(index, currentArr, arr,targetSum-arr[index],result)
        currentArr.pop()
    }
    let result2 = SubsetWithGivenSum(index + 1, currentArr, arr, targetSum, result)
    if (result1 != null && result1.length > 0) {
        result2.concat(result1)
    }
    return result2
}