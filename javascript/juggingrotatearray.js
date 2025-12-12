function rotateArr(arr, d) {
    // code here
    let n = arr.length
    d = d % n
    let cycles = gcd(n, d)
    for (let i = 0; i < cycles; i++) {
        let j = i;
        let nextIdx;
        let temp = arr[i]
        while (true) {
            nextIdx = (j + d) % n
            if (nextIdx == i) {
                break
            }
            arr[j] = arr[nextIdx]
            j = nextIdx
        }
        arr[j] = temp
    }
    return arr
}

function gcd(a, b) {
    while (b !== 0) {
        let temp = b;
        b = a % b;
        a = temp;
    }
    return a;
}

console.log(rotateArr([1,2,3,4,5],3))