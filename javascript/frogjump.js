function frogJump(n, heights) {
    // Write your code here.
    return f(n - 1, heights)
}
var cache = {}

function f(n, heights) {
    if (n == 0) {
        return 0
    }
    if (cache.hasOwnProperty(n)) {
        return cache[n]
    }
    let energyL = f(n - 1, heights) + Math.abs(heights[n - 1] - heights[n])
    let energyR = 99
    if (n > 1) {
        energyR = f(n - 2, heights) + Math.abs(heights[n - 2] - heights[n])
    }
    cache[n] = Math.min(energyL, energyR)
    return Math.min(energyL, energyR)
}

// console.log(frogJump(4, [10, 20, 30, 10]))
// console.log(frogJump(3, [10, 50, 10]))
// console.log(frogJump(8, [7, 4, 4, 2, 6, 6, 3, 4]))
console.log(frogJump(6, [4, 8, 3, 10, 4, 4]))