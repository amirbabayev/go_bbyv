import math
import sys

def digit_to_char(d: int) -> str:
    # 0-9 -> '0'..'9'; 10->'A', 11->'B', ... up to 35->'Z'
    if d < 10:
        return chr(ord('0') + d)
    return chr(ord('A') + (d - 10))

def convert_integer_part(n: int, base: int) -> str:
    # Algorithm 1: repeated division
    if n == 0:
        return "0"
    digits: list[str] = []
    while n > 0:
        digits.append(digit_to_char(n % base))
        n //= base
    digits.reverse()
    return "".join(digits)

def convert_fraction_part(frac: float, base: int, s: int) -> str:
    # Algorithm 2: repeated multiplication (s digits), with small FP guard
    if frac <= 0.0:
        return "0" * s
    out: list[str] = []
    f = frac
    for _ in range(s):
        f *= base
        d = int(math.floor(f + 1e-12))  # smooth 15.999999999 -> 16
        if d >= base:
            d = base - 1
        out.append(digit_to_char(d))
        f -= d
    return "".join(out)

def calc_significant_digits(base: int, eps: float) -> int:
    # s = ceil( ln(1/eps) / ln(base) ), ensure s >= 1
    s = math.ceil(math.log(1.0 / eps) / math.log(base))
    return max(s, 1)

def main():
    if len(sys.argv) < 4:
        print("Usage: python3 main.py <decimal_number> <radix_r> <epsilon>")
        return

    try:
        x10 = float(sys.argv[1])
        r = int(sys.argv[2])
        eps = float(sys.argv[3])
    except ValueError:
        print("Invalid input format. Example: python3 main.py 15.1 16 1e-4")
        return

    if not (2 <= r <= 36):
        print("Invalid radix. Base must be between 2 and 36.")
        return
    if not (0 < eps < 1):
        print("Invalid epsilon. Use 1e-4 or 1e-6 (not 1-4).")
        return

    s = math.ceil(math.log(1 / eps) / math.log(r))
    s = max(s, 1)

    sign = '-' if x10 < 0 else ''
    x10 = abs(x10)
    int_part = int(math.floor(x10))
    frac_part = x10 - int_part

    int_str = convert_integer_part(int_part, r)
    frac_str = convert_fraction_part(frac_part, r, s)

    print("I THE INITIAL DATA")
    print(f"    1.1 The initial decimal number: x_10 = {sign}{x10}")
    print(f"    1.2 The radix of the target numeral system: r = {r}")
    print(f"    1.3 The required precision of the converted number: epsilon_sup = {eps}")

    print("II THE RESULTS OF THE CONVERSION")
    print(f"    2.1 The required number of the significant numerals s = {s}")
    print(f"        that corresponds the given precision epsilon_sup = {eps}")
    print(f"    2.2 The result of the conversion: x_{r} = {sign}{int_str}.{frac_str}")

if __name__ == "__main__":
    main()
