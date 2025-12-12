// function maxProfitRec(price, start, end) {
//     let res = 0;
//     console.log("start:",start,"end:",end)
//     // Consider every valid pair, find the profit with it
//     // and recursively find profits on left and right of it
//     for (let i = start; i < end; i++) {
//         for (let j = i + 1; j <= end; j++) {
//             if (price[j] > price[i]) {
//                 let curr = (price[j] - price[i]) +
//                     maxProfitRec(price, start, i - 1) +
//                     maxProfitRec(price, j + 1, end);
//                 res = Math.max(res, curr);
//             }
//         }
//     }
//     return res;
// }

// // Wrapper function
// function maximumProfit(prices) {
//     return maxProfitRec(prices, 0, prices.length - 1);
// }

// const prices = [100, 180, 260, 310, 40, 535, 695];
// console.log(prices)
// console.log(maximumProfit(prices));


////////////////
function maximumProfit(prices) {
    let n = prices.length;
    let lMin = prices[0];  // Local Minima
    let lMax = prices[0];  // Local Maxima
    let res = 0;

    let i = 0;
    while (i < n - 1) {

        // Find local minima
        while (i < n - 1 && prices[i] >= prices[i + 1]) { i++; }
        lMin = prices[i];

        // Local Maxima
        while (i < n - 1 && prices[i] <= prices[i + 1]) { i++; }
        lMax = prices[i];

        // Add current profit
        res += (lMax - lMin);
    }

    return res;
}

const prices = [100, 180, 260, 310, 40, 535, 695];
console.log(maximumProfit(prices));