a = [54, 23, 32, 45, 8, 4, 54, 5]


def show(label, gap=None):
    """
    just so that i can visualize it better ;-;
    """

    items = []
    for index, value in enumerate(a):
        items.append(" _" if index == gap else f"{value:2}")
    print(f"  {label:<12} [{', '.join(items)}]")


show("start")

for i in range(1, len(a)):
    key = a[i]
    j = i - 1

    print(f"\nRound {i}: key = {key}")
    show("pick up", gap=i)

    while j >= 0 and a[j] > key:
        a[j + 1] = a[j]
        show(f"shift {a[j]}", gap=j)
        j -= 1

    a[j + 1] = key
    show(f"drop {key}")
