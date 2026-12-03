import re

with open('./input.txt', 'r') as f:
    ls = f.readlines()

s = 0
m = {
    'one': '1',
    'two': '2',
    'three': '3',
    'four': '4',
    'five': '5',
    'six': '6',
    'seven': '7',
    'eight': '8',
    'nine': '9'
}

def check_line(line):
    matches = re.findall(r'[1-9]|one|two|three|four|five|six|seven|eight|nine', line)
    f = m[matches[0]] if matches[0] in m.keys() else matches[0]
    l = m[matches[-1]] if matches[-1] in m.keys() else matches[-1]
    print(line, f+l)
    return f + l


for l in ls:
    l = l.strip('\n')
    d = check_line(l)
    s += int(d)

print(s)
