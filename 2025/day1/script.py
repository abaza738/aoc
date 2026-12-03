with open("./input.txt", "r") as r:
    ls = r.readlines()
p = 50
a = 0
b = 0
for l in ls:
    x = int(l.lstrip("R")) if l.startswith("R") else int(l.lstrip("L")) * -1
    p += x
    p = p % 100
    d = 1 if p == 0 else 0
    a += d
    b += d + (x // 100) + 1
print(a)
print(b)
