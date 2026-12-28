# Greedy Algorithms
- It builds a solution step by step
- At each step, it picks whichever option looks best *right now*, without reconsidering earlier choices or looking ahead
- It never backtracks

- **Conditions** for when Greedy Algorithms give the most Optimal Answer:
    - 1) **Greedy-Choice Property**: A locally best choice can always be extended to a globally best solution
    - 2) **Optimal substructure**: after making a choice, what's left is a smaller version of the same problem

- **Examples**
    - **When Greedy works**: Give 63 Cents using US Coins
        - The approach is to take the largest coin that fits: 25, 25, 10 then 1, 1, 1
        - This is optimal here, as 6 coins

    - **When Greedy fails**: Give 6 with 1, 3, 4 Coins
        - Greedily, it gives 4 + 1 + 1 (3 Coins)
        - But, the Optimal Solution is: 3 + 3 (2 Coins)

        - In situations like these, approaches like [[Dynamic Programming]] are utilized
