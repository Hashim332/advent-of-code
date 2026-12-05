data = "groovyyoyo"
points = {"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}

data = "r" + data
distance = 0
for l in range(len(data) - 1):
    r = l + 1
    if data[l] == data[r]:
        continue

    max_d = 0

    while r < len(data) - 1:
        # probs need to track prev best and curr best or indices etc. 

        r += 1

