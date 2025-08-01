import csv
import matplotlib.pyplot as plt

flips = []
ratios = []

with open('coin_flip.csv', newline='') as csvfile:
    reader = csv.DictReader(csvfile)
    for row in reader:
        flips.append(int(row['Flips']))
        ratios.append(float(row['HeadsRatio']))

plt.figure(figsize=(10, 6))
plt.plot(flips, ratios, label="HeadsRatio")
plt.axhline(y=0.51, color='r', linestyle='--', label="Bias Line (0.51)")
plt.axhline(y=0.5, color='gray', linestyle=':', label="Fair Coin (0.50)")
plt.xlabel("Number of Flips")
plt.ylabel("Heads Ratio")
plt.title("Monte Carlo Coin Flip Convergence (Bias = 0.51)")
plt.legend()
plt.grid(True)
plt.tight_layout()
plt.show()