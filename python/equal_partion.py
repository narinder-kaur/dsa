# Online Python compiler (interpreter) to run Python online.
# Write Python 3 code in this online editor and run it.
print("Try programiz.pro")

def can_partition(nums) -> bool:
        # Compute the total sum of the nums array and divide by 2 (partition sum)
        total_sum, remainder = divmod(sum(nums), 2)
      
        # If the sum of nums is odd, we cannot partition it into two equal subsets
        if remainder:
            return False
      
        # Initialize a boolean array that will keep track of possible sums
        can_partition = [True] + [False] * total_sum
      
        # Loop through each number in the nums array
        for num in nums:
            # Check each possible sum in reverse (to avoid using the same number twice)
            for j in range(total_sum, num - 1, -1):
                # Update the can_partition array
                # True if the number itself can form the sum
                # or if the sum can be formed by adding the number to a previously possible sum
                can_partition[j] = can_partition[j] or can_partition[j - num]
      
        # The last element in the can_partition array indicates if we can partition
        # nums into two equal subsets
        return can_partition[total_sum]

nums = [1,8,11,5,3]
print(can_partition(nums))
