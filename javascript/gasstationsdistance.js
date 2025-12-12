console.log("Hello, World!");

class Solution {
    /**
    * @param number[] stations
    * @param number k

    * @returns float
    */
    findSmallestMaxDist(stations, k) {
        // code here
        let diff = 0.01
        let low = parseFloat(0)
        let high = findMax(stations)

        while (high - low > diff) {
            let mid = (high + low) / 2
            if (countOfStations(stations, mid) > k) {
                low = mid
            } else {
                high = mid
            }
        }
        return high
    }
}

function findMax(stations) {
    let max = 0
    let n = stations.length - 1
    for (let i = 0; i < n; i++) {
        max = Math.max(max, stations[i + 1] - stations[i])
    }
    return parseFloat(max)
}

function countOfStations(stations, dist) {
    console.log(stations,dist)
    let count = 0
    let n = stations.length - 1
    for (let i = 0; i < n; i++) {
        diff = (stations[i + 1] - stations[i])
        number = diff / dist
        if (number == diff / dist) {
            number--
        }
        count = count + number
    }

    return count;
}


console.log(new Solution().findSmallestMaxDist([1, 2, 3, 4, 5, 6, 7, 8, 9, 10], 9))