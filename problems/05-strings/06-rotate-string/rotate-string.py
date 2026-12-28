def is_rotation_bruteforce(s, t):
    # Try every rotations of "s"

    if len(s) != len(t):
        return False

    if not s and not t:
        return True

    for i in range(len(s)):
        rotated = s[i:] + s[:i]

        if rotated == t:
            return True

    return False


def is_rotation_optimal(s, t):
    # Do t+t, then check if "s" is a substring of that

    if len(s) != len(t):
        return False

    joined = t + t

    return s in joined


def main():
    s, t = input(">> ").split()

    print(is_rotation_bruteforce(s, t))
    print(is_rotation_optimal(s, t))


if __name__ == "__main__":
    main()
