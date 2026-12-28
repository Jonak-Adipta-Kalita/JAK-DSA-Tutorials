def is_isomorphic(s, t):
    if len(s) != len(t):
        return False

    s_to_t: dict[str, str] = {}
    t_to_s: dict[str, str] = {}

    for source, target in zip(s, t):
        if source in s_to_t and s_to_t[source] != target:
            return False

        if target in t_to_s and t_to_s[target] != source:
            return False

        s_to_t[source] = target
        t_to_s[target] = source

    return True


def main():
    s, t = input(">> ").split()

    print(is_isomorphic(s, t))


if __name__ == "__main__":
    main()
