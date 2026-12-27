from collections import Counter


def use_hash_array(arr, queries):
    # precompute
    min_value = min(arr, default=0)
    max_value = max(arr, default=0)

    hash_array = [0] * (max_value - min_value + 1)
    for number in arr:
        hash_array[number - min_value] += 1

    for number in queries:
        if number < min_value or number > max_value:
            print(0)
        else:
            print(hash_array[number - min_value])


def use_hash_map(arr, queries):
    # precompute
    hash_map = Counter(arr)

    for number in queries:
        print(hash_map[number])


def main():
    arr = [1, 3, 2, 1, 3, 1]
    queries = [1, 4, 2, 3, 12]

    # use_hash_array(arr, queries)
    use_hash_map(arr, queries)


if __name__ == "__main__":
    main()
