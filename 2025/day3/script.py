import sys
f = './test.txt' if sys.argv.count('test') > 0 else './input.txt'
with open(f, 'r') as r:
  ls = r.readlines()
s = 0
for l in ls:
  l = l.strip('\n')
  m = 0
  for i in range(len(l) - 1):
    for j in range(i + 1, len(l)):
      if int(l[i] + l[j]) > m:
        m = int(l[i] + l[j])
  s += m
print(s)
