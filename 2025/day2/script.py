import sys
f = "./test.txt" if sys.argv.count('test') == 1 else "./input.txt"
with open(f, "r") as r:
  rs = r.readline().split(",")
iv = set()
c = 0
for i in rs:
  both = i.split('-')
  for id in range(int(both[0]), int(both[1])):
    c += 1
    if f'{id}'[0:len(f'{id}')//2] == f'{id}'[len(f'{id}')//2:]:
      iv.add(id)
print(sum(iv), c)