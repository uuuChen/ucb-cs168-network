import util

# Your program should send TTLs in the range [1, TRACEROUTE_MAX_TTL] inclusive.
# Technically IPv4 supports TTLs up to 255, but in practice this is excessive.
# Most traceroute implementations cap at approximately 30.  The unit tests
# assume you don't change this number.
TRACEROUTE_MAX_TTL = 30

# Cisco seems to have standardized on UDP ports [33434, 33464] for traceroute.
# While not a formal standard, it appears that some routers on the internet
# will only respond with time exceeeded ICMP messages to UDP packets send to
# those ports.  Ultimately, you can choose whatever port you like, but that
# range seems to give more interesting results.
TRACEROUTE_PORT_NUMBER = 33434  # Cisco traceroute port number.

# Sometimes packets on the internet get dropped.  PROBE_ATTEMPT_COUNT is the
# maximum number of times your traceroute function should attempt to probe a
# single router before giving up and moving on.
PROBE_ATTEMPT_COUNT = 3

class IPv4:
    # Each member below is a field from the IPv4 packet header.  They are
    # listed below in the order they appear in the packet.  All fields should
    # be stored in host byte order.
    #
    # You should only modify the __init__() method of this class.
    version: int
    header_len: int  # Note length in bytes, not the value in the packet.
    tos: int         # Also called DSCP and ECN bits (i.e. on wikipedia).
    length: int      # Total length of the packet.
    id: int
    flags: int
    frag_offset: int
    ttl: int
    proto: int
    cksum: int
    src: str
    dst: str

    def __init__(self, buffer: bytes):
        self.version = buffer[0] >> 4
        self.header_len = (buffer[0] & 0x0F) * 4
        self.tos = buffer[1]
        self.length = int.from_bytes(buffer[2:4], byteorder='big')
        self.id = int.from_bytes(buffer[4:6], byteorder='big')
        self.flags = buffer[6] >> 5
        flags_and_offset = int.from_bytes(buffer[6:8], byteorder='big')
        self.frag_offset = flags_and_offset & 0x1FFF
        self.ttl = buffer[8]
        self.proto = buffer[9]
        self.cksum = int.from_bytes(buffer[10:12], byteorder='big')
        self.src = '{}.{}.{}.{}'.format(buffer[12], buffer[13], buffer[14], buffer[15])
        self.dst = '{}.{}.{}.{}'.format(buffer[16], buffer[17], buffer[18], buffer[19])


    def __str__(self) -> str:
        return f"IPv{self.version} (tos 0x{self.tos:x}, ttl {self.ttl}, " + \
            f"id {self.id}, flags 0x{self.flags:x}, " + \
            f"ofsset {self.frag_offset}, " + \
            f"proto {self.proto}, header_len {self.header_len}, " + \
            f"len {self.length}, cksum 0x{self.cksum:x}) " + \
            f"{self.src} > {self.dst}"


class ICMP:
    # Each member below is a field from the ICMP header.  They are listed below
    # in the order they appear in the packet.  All fields should be stored in
    # host byte order.
    #
    # You should only modify the __init__() function of this class.
    type: int
    code: int
    cksum: int

    def __init__(self, buffer: bytes):
        self.type = buffer[0]
        self.code = buffer[1]
        self.cksum = int.from_bytes(buffer[2:4], byteorder='big')
    
    def __str__(self) -> str:
        return f"ICMP (type {self.type}, code {self.code}, " + \
            f"cksum 0x{self.cksum:x})"


class UDP:
    # Each member below is a field from the UDP header.  They are listed below
    # in the order they appear in the packet.  All fields should be stored in
    # host byte order.
    #
    # You should only modify the __init__() function of this class.
    src_port: int
    dst_port: int
    len: int
    cksum: int

    def __init__(self, buffer: bytes):
        self.src_port = int.from_bytes(buffer[0:2], byteorder='big')
        self.dst_port = int.from_bytes(buffer[2:4], byteorder='big')
        self.len = int.from_bytes(buffer[4:6], byteorder='big')
        self.cksum = int.from_bytes(buffer[6:8], byteorder='big')

    def __str__(self) -> str:
        return f"UDP (src_port {self.src_port}, dst_port {self.dst_port}, " + \
            f"len {self.len}, cksum 0x{self.cksum:x})"

# TODO feel free to add helper functions if you'd like
IPV4_PROTO_ICMP = 1
IPV4_PROTO_UDP = 17

ICMP_TYPE_DESTINATION_UNREACHABLE = 3
ICMP_TYPE_TIME_EXCEEDED = 11
ICMP_CODE_TTL_EXPIRED = 0
ICMP_CODE_PORT_UNREACHABLE = 3

IPV4_MIN_HEADER_LEN = 20
ICMP_HEADER_LEN = 8
UDP_HEADER_LEN = 8

def parse_response(buf: bytes):
    if len(buf) < IPV4_MIN_HEADER_LEN:
        return None

    outer = IPv4(buf)
    if outer.version != 4 or outer.header_len < IPV4_MIN_HEADER_LEN \
        or outer.proto != IPV4_PROTO_ICMP:
        return None

    icmp_start = outer.header_len
    if len(buf) < icmp_start + ICMP_HEADER_LEN:
        return None
    icmp = ICMP(buf[icmp_start:])
    if icmp.type not in [ICMP_TYPE_DESTINATION_UNREACHABLE, ICMP_TYPE_TIME_EXCEEDED]:
        return None
    if icmp.type == ICMP_TYPE_TIME_EXCEEDED and icmp.code != ICMP_CODE_TTL_EXPIRED:
        return None

    inner_start = icmp_start + ICMP_HEADER_LEN
    if len(buf) < inner_start + IPV4_MIN_HEADER_LEN:
        return None
    inner = IPv4(buf[inner_start:])
    if inner.version != 4 or inner.header_len < IPV4_MIN_HEADER_LEN \
        or inner.proto != IPV4_PROTO_UDP:
        return None

    udp_start = inner_start + inner.header_len
    if len(buf) < udp_start + UDP_HEADER_LEN:
        return None
    udp = UDP(buf[udp_start:])
    return outer, icmp, inner, udp

def id_to_port(id: int) -> int:
    return TRACEROUTE_PORT_NUMBER + id - 1

def port_to_id(port: int) -> int:
    return port - TRACEROUTE_PORT_NUMBER + 1

def id_to_ttl(id: int) -> int:
    return int((id-1) / PROBE_ATTEMPT_COUNT) + 1

def traceroute(sendsock: util.Socket, recvsock: util.Socket, ip: str) \
        -> list[list[str]]:
    """ Run traceroute and returns the discovered path.

    Calls util.print_result() on the result of each TTL's probes to show
    progress.

    Arguments:
    sendsock -- This is a UDP socket you will use to send traceroute probes.
    recvsock -- This is the socket on which you will receive ICMP responses.
    ip -- This is the IP address of the end host you will be tracerouting.

    Returns:
    A list of lists representing the routers discovered for each ttl that was
    probed.  The ith list contains all of the routers found with TTL probe of
    i+1.   The routers discovered in the ith list can be in any order.  If no
    routers were found, the ith list can be empty.  If `ip` is discovered, it
    should be included as the final element in the list.
    """

    # TODO Add your implementation
    msg = "traceroute probe"
    routers = [[] for _ in range(TRACEROUTE_MAX_TTL)]
    send_id = 0
    for send_ttl in range(1, TRACEROUTE_MAX_TTL+1):
        send_ports = set()
        seen_ips = dict()

        for _ in range(1, PROBE_ATTEMPT_COUNT+1):
            sendsock.set_ttl(send_ttl)
            send_id += 1
            send_port = id_to_port(send_id)
            send_ports.add(send_port)
            _ = sendsock.sendto(msg.encode(), (ip, send_port))

        while len(send_ports) > 0 and recvsock.recv_select():
            bytes, _ = recvsock.recvfrom()

            parsed = parse_response(bytes)
            if parsed is None:
                continue
            outer, icmp, inner, udp = parsed

            port = udp.dst_port
            router_ip = outer.src

            if inner.dst != ip or port not in send_ports:
                continue
            send_ports.discard(port)

            if router_ip not in seen_ips:
                seen_ips[router_ip] = True
                routers[send_ttl-1].append(router_ip)

            if router_ip == ip:
                routers[send_ttl-1] = [ip]
                break

        util.print_result(routers[send_ttl-1], send_ttl)
        if ip in routers[send_ttl-1]:
            return routers[:send_ttl]

    return routers


if __name__ == '__main__':
    args = util.parse_args()
    ip_addr = util.gethostbyname(args.host)
    print(f"traceroute to {args.host} ({ip_addr})")
    print(traceroute(util.Socket.make_udp(), util.Socket.make_icmp(), ip_addr))
