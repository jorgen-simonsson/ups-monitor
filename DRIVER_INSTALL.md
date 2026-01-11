
# Install and configure NUT for a DIGITUS DN-170076 UPS on Ubuntu (USB)

This guide installs **NUT (Network UPS Tools)** on Ubuntu and configures the **DIGITUS DN-170076** to work over USB using the **`nutdrv_qx`** driver (Megatec protocol).

---

## 1) Install NUT packages

```bash
sudo apt update
sudo apt install nut nut-server nut-client
```

---

## 2) Configure NUT

### Edit `/etc/nut/nut.conf`

```bash
sudo nano /etc/nut/nut.conf
```

Set the mode to standalone:

```
MODE=standalone
```

### Edit `/etc/nut/ups.conf`

```bash
sudo nano /etc/nut/ups.conf
```

Add the UPS configuration:

```ini
[digitus]
  driver = nutdrv_qx
  port = auto
  desc = "DIGITUS DN-170076 UPS (USB)"

  vendorid = "0001"
  productid = "0000"
  product = "MEC0003"
  vendor = "MEC"

  # Required for this model to work correctly
  protocol = "megatec"
  novendor

  # Helpful defaults (used if the UPS does not report them reliably)
  default.battery.voltage.low  = 20.81
  default.battery.voltage.high = 27.40
```

---

## 3) Start and enable services

```bash
sudo systemctl enable --now nut-server.service
sudo systemctl enable --now nut-driver-enumerator.path
sudo systemctl start nut-driver-enumerator.service
sudo systemctl start nut-driver@digitus.service
```

---

## 4) Test operation

Check service status:

```bash
systemctl status nut-driver@digitus.service --no-pager
systemctl status nut-server.service --no-pager
```

Query the UPS:

```bash
upsc digitus@localhost
```






