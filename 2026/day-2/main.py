data = "groovyyoyo"
points = {"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}

data = "r" + data
distance = 0
for l in range(len(data) - 1):
    r = l + 1
    max_d = 0
    print(l)
    while r < len(data) - 1:
        print("     ", r)
        r += 1
