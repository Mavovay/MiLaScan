# Import library
import socket
from concurrent.futures import ThreadPoolExecutor
from typing import override

target_ip = "127.0.0.1"

# Scan host and port
# def scan(target_ip, port):
#     with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
#         s.settimeout(0.5)
#         if s.connect_ex((target_ip, port)) == 0:
#             return port

# with ThreadPoolExecutor(max_workers=100) as ex:
#     results = ex.map(lambda p: scan(target_ip, p), range(1, 1025))
# print("Open ports:", [p for p in results if p])
#

class scanPort() :
    def __init__(self, ip_target, port=None) -> None:
        self.ip_target = ip_target
        self.port = port
        self.portlist()

    def portlist(self) :
        with open(file="../list/top_port.json", mode="r", encoding="UTF-8") as top_port :
            data = json.load(top_port)

        for port, service in data.items() :
            if self.ip_target == port :
                print(int(port), service)

    def scan(self) :
        pass

    def report(self) :
        pass
