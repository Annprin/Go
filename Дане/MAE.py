import numpy as np


def regr(k1, k2, k3):
    s = input()
    x = np.array(list(map(int, s.split())))
    s = input()
    z = np.array(list(map(int, s.split())))
    return k1 * x + k2 * z + k3


s = input().split()
k1, k2, k3 = float(s[0]), float(s[1]), float(s[2])
n = int(input())
s = input()
y = np.array(list(map(int, s.split())))
pred = regr(k1, k2, k3)
mae = 1 / n * sum(abs(pred - y))
print(f"{mae:.3f}")