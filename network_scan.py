import subprocess, re

# Get device ip
device_ip_addr = subprocess.run(args=["ipconfig"], capture_output=True, text=True, check=True).stdout
subnet_mask = re.findall(r"Subnet Mask[.]*: ([\d.]+)", device_ip_addr)
print(subnet_mask)
