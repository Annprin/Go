s = input().split()
N, K = int(s[0]), int(s[1])
res = N // K if N % K else N // K - 1
if res < 0:
    res = 0
print(res)