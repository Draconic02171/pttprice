# pttprice
a simple single file cli utils for checking oil price in thailand, using PTT API

### Why I buit this?
I just need a quick way to check the oil price without the need of opening a brower

### how to build
```bash
git clone https://github.com/Draconic02171/pttprice
cd pttprice
go build .

#optional, for systemwide access
sudo mv pttprice /usr/local/bin
```
---
to use, simply run 
```bash
pttprice
```

the result should be like this
```
OilType                        | Price (THB/L)
───────────────────────────────────────────────
Diesel B20                     │         29.94
Diesel                         │         34.94
Gasohol E20                    │         29.94
Gasohol 91                     │         34.57
Gasohol 95                     │         34.94
Gasoline 95                    │         43.93
Super Power GSH95              │         47.79
Premium Diesel                 │         50.05
Super Power X99                │         49.79
```
