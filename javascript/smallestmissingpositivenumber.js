// JavaScript program to find the smallest positive missing number 
// by marking indices

// Function for finding the first missing positive number
function missingNumber(arr) {
    let n = arr.length;
    let flag = false;

    // Check if 1 is present in array or not
    for (let i = 0; i < n; i++) {
        if (arr[i] === 1) {
            flag = true;
            break;
        }
    }

    // If 1 is not present
    if (!flag) return 1;

    // Change out of range values to 1
    for (let i = 0; i < n; i++) {
        if (arr[i] <= 0 || arr[i] > n) arr[i] = 1;
    }

    // Mark the occurrence of numbers 
    // directly within the same array
    for (let i = 0; i < n; i++) {
        console.log(arr[i] - 1)
        console.log((arr[i] - 1) % n)
        arr[(arr[i] - 1) % n] += n;
    }

    // Finding which index has value less than n
    for (let i = 0; i < n; i++) {
        if (arr[i] <= n) return i + 1;
    }

    // If array has values from 1 to n
    return n + 1;
}

let arr = [2, -3, 4, 1, 1, 7];
console.log(missingNumber(arr));