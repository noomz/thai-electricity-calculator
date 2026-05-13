# NOTICE

## Disclaimer of affiliation

This is an **independent open-source project**. It is **not affiliated with, endorsed by, or sponsored by**:

- การไฟฟ้าส่วนภูมิภาค (Provincial Electricity Authority — PEA)
- การไฟฟ้านครหลวง (Metropolitan Electricity Authority — MEA)
- คณะกรรมการกำกับกิจการพลังงาน (Energy Regulatory Commission — ERC / กกพ.)
- กระทรวงพลังงาน (Ministry of Energy)
- การไฟฟ้าฝ่ายผลิตแห่งประเทศไทย (EGAT)

For **official billing**, always consult your utility provider's calculator and your actual meter reading. This tool's results are **estimates** and may differ from your final bill due to:

- Holiday/weekend classification differences (TOU calculations)
- Mid-period FT rate changes
- Discount programs (3% government subsidy, free-tier ≤50 kWh, etc.) not modeled
- Rounding-rule differences between implementations
- Tariff changes published after the last data update

## Sources & legal basis

Tariff rates and FT (fuel adjustment) values are sourced from official **ERC notifications** (ประกาศคณะกรรมการกำกับกิจการพลังงาน เรื่อง อัตราค่าไฟฟ้า). These are regulatory documents issued by a Thai government body.

Per **Thai Copyright Act B.E. 2537 (1994), §7(3)**:

> "The following shall not be deemed copyright works under this Act:
> (3) Regulations, by-laws, notifications, orders, explanations and official correspondence of Ministries, Sub-Ministries, Departments or any other government or local units"

Tariff rates issued by the ERC fall within this exemption. The numerical values in `data/tariffs.json` and `data/ft-history.json` are therefore **public regulatory facts**, not subject to copyright, and are released into the public domain under **CC0-1.0**.

PEA's bill-estimator JavaScript was used as a convenient cross-verification source for numerical values only. No code, comments, structure, UI, or other creative content from PEA's site has been copied. Our implementation in `go/` and `js/` is original work licensed under MIT.

## Verification policy

If you find a discrepancy between this calculator and your actual PEA/MEA bill:

1. Your bill is authoritative.
2. Open a GitHub issue with your tariff type, kWh, billing period, and the actual amount.
3. ERC's published notification is the ground-truth source.

## No warranty

```
THIS SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY ARISING
FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
DEALINGS IN THE SOFTWARE.
```

Do not rely on this library for legal, financial, or regulatory-compliance purposes.
