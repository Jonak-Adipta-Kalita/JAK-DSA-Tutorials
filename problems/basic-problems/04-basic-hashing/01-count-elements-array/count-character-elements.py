from collections import Counter


def use_hash_array(arr, queries):
    # precompute
    hash_array = [0] * 256
    for ch in arr:
        hash_array[ord(ch)] += 1

    for ch in queries:
        print(hash_array[ord(ch)])


def use_hash_map(arr, queries):
    # precompute
    hash_map = Counter(arr)

    for ch in queries:
        print(hash_map[ch])


def main():
    arr = ["a", "b", "c", "a", "b", "a"]
    queries = ["a", "b", "c", "z"]

    # use_hash_array(arr, queries)
    use_hash_map(arr, queries)


if __name__ == "__main__":
    main()
