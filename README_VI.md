# VPN-UI v1.0.0 — Bản phát hành ổn định đầu tiên

[English](README.md) | [فارسی](README_FA.md) | [العربية](README_AR.md) | [Español](README_ES.md) | [Bahasa Indonesia](README_ID.md) | [日本語](README_JA.md) | [Português (Brasil)](README_PT_BR.md) | [Русский](README_RU.md) | [Türkçe](README_TR.md) | [Українська](README_UK.md) | [Tiếng Việt](README_VI.md) | [简体中文](README_ZH.md) | [繁體中文](README_ZH_TW.md)

[**Tham khảo tùy chọn bảng điều khiển**](#panel-options)

VPN-UI là bảng quản lý VPN đa giao thức. **v1.0.0 là bản phát hành ổn định đầu tiên của nhánh phân nhánh này.** Nguồn, trình cài đặt và bản cập nhật đến từ [admin6501/vpn-ui](https://github.com/admin6501/vpn-ui), dựa trên [Sir-MmD/vpn-ui](https://github.com/Sir-MmD/vpn-ui) và [3X-UI](https://github.com/MHSanaei/3x-ui).

## Mười ba ngôn ngữ

Bảng điều khiển, trang trình duyệt đăng ký, bot Telegram tích hợp và các điều khiển giao diện người dùng dùng chung hỗ trợ tiếng Anh, tiếng Ba Tư, tiếng Ả Rập, tiếng Tây Ban Nha, tiếng Indonesia, tiếng Nhật, tiếng Bồ Đào Nha Brazil, tiếng Nga, tiếng Thổ Nhĩ Kỳ, tiếng Ukraina, tiếng Việt, tiếng Trung giản thể và tiếng Trung phồn thể. Chọn ngôn ngữ web trong bộ chọn ngôn ngữ; định cấu hình ngôn ngữ bot trong cài đặt Telegram. Bot sử dụng ngôn ngữ được định cấu hình, không phải tùy chọn tự động riêng biệt cho mỗi cuộc trò chuyện Telegram.

Các yêu cầu web giữ ngôn ngữ riêng của chúng, bao gồm các yêu cầu đăng ký và bảng điều khiển đồng thời. Các biến thể khu vực sẽ phân giải thành các ngôn ngữ được hỗ trợ. Hộp thoại, lịch và phân trang sử dụng ngôn ngữ đã chọn. Mã định danh giao thức, khóa cấu hình, tên lệnh và đầu ra chẩn đoán vẫn giữ nguyên cú pháp ban đầu. Trình cài đặt thiết bị đầu cuối sử dụng tiếng Anh; trình hướng dẫn di chuyển cung cấp tiếng Ba Tư và tiếng Anh. Xem [docs/TRANSLATIONS.md](#guide-docs-translations-md).

## Giao thức và lõi

| Thời gian chạy | Giao thức và triển khai |
| --- | --- |
| X-quang kèm theo | VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy, WireGuard |
| Phụ trợ VPN di động | OpenVPN (TCP/UDP), OpenConnect (ocserv), L2TP, PPTP, SSTP và IKEv2 |
| Đường hầm hạt nhân | WireGuard (`wg-c`), AmneziaWG (`awg`) và GRE, với IPsec hoặc FOU tùy chọn nếu được hỗ trợ |
| Rơle tích hợp | Proxy MTProto và proxy SSH với xác thực trên mỗi tài khoản |

IPsec có thể được lựa chọn trong cài đặt lõi và cũng là phần phụ thuộc chung của L2TP/IKEv2. Các phần phụ thuộc cần thiết sẽ được giữ lại trong khi lõi đã cài đặt khác cần chúng. Kernel WireGuard và Xray WireGuard gốc là những cách triển khai khác nhau. Tính năng SSH tích hợp chuyển tiếp lưu lượng VPN; nó không cung cấp shell gốc.

Các tệp nhị phân đầy đủ bao gồm các chương trình phụ trợ di động, lõi Xray được vá, máy khách ACME và sáu tệp dữ liệu địa lý: base, geoip/geosite của Iran và Nga. Các gói hệ điều hành, mô-đun hạt nhân, tiêu đề hạt nhân và DKMS vẫn là yêu cầu của máy chủ. Trang Lõi hiển thị tiến trình cài đặt, các điều kiện tiên quyết còn thiếu và trạng thái dịch vụ thực tế. Plain GRE không được mã hóa trừ khi IPsec được bật; PPTP là một giao thức kế thừa. Xem [docs/ARCHITECTURE.md](#guide-docs-architecture-md).

## Người dùng, nhóm và đăng ký

Quản lý khách hàng trong **Người dùng**, cơ sở hạ tầng trong **Inbounds** và các nhiệm vụ gửi đến có thể sử dụng lại trong **Nhóm**. Một tài khoản có thể sử dụng một số điểm đến và vị trí tương thích với hạn ngạch và đăng ký chung. Nhóm thay đổi cập nhật bài tập mà không thay thế thông tin xác thực tài khoản. Chuyển đổi thành viên cá nhân và chuyển đổi tài khoản toàn cầu vẫn tách biệt.

Giới hạn lưu lượng truy cập được lưu trữ theo byte mặc dù tên trường API `totalGB`. Tài khoản có giới hạn lưu lượng bằng 0 sẽ không giới hạn lưu lượng truy cập; hết hạn bằng 0 nghĩa là không giới hạn thời gian. Kế hoạch trì hoãn bắt đầu bắt đầu từ lần sử dụng đầu tiên. Tổng số tổng quan tính các tài khoản duy nhất, không phải một người dùng cho mỗi thành viên. Chia sẻ ID đăng ký giữa các tài khoản khác nhau sẽ xuất bản cấu hình của chúng cùng nhau; nó không hợp nhất danh tính của họ hoặc biến các giới hạn riêng biệt của họ thành một hạn ngạch tài khoản chung.

Lõi đi kèm phân bổ việc sử dụng mới cho nguồn gửi đến của nó. Thông tin tài khoản hiển thị riêng phần chia sẻ được đo lường và mọi phần còn lại chưa được phân bổ trong lịch sử. Nâng cấp duy trì việc sử dụng hiện tại; bản ghi chỉ dành cho tài khoản cũ không thể tạo lại sự phân chia lịch sử. Điểm cuối Proxy bên ngoài được sử dụng nhất quán trong quá trình xuất tài khoản/cấu hình. Có thể tải xuống cấu hình OpenVPN và tệp ngang hàng WireGuard từ chế độ xem cấu hình tương ứng của chúng.

### Gia hạn, thiết lập lại lưu lượng và đóng băng

**Người dùng → menu ba chấm của khách hàng → Gia hạn** xóa nội dung tải lên/tải xuống hiện tại trên các tư cách thành viên, bắt đầu thời hạn gói đầy đủ kể từ bây giờ và kích hoạt tài khoản. Các gói chỉ lưu lượng truy cập, chỉ thời gian, kết hợp và hoàn toàn không giới hạn được hỗ trợ. Hạn ngạch, mật khẩu, UUID, ID đăng ký, khóa thiết bị, địa chỉ ngang hàng và quyền truy cập gửi đến không thay đổi. Khoảng thời gian kế thừa không xác định yêu cầu số ngày một lần và ghi nhớ nó.

**Đặt lại lưu lượng truy cập** xóa mức sử dụng hiện tại mà không cần khởi động lại khi hết hạn hoặc kích hoạt tài khoản bị vô hiệu hóa theo cách thủ công. **Đóng băng** tạm dừng những ngày còn lại; rã đông sẽ khôi phục phần còn lại. Thay vào đó, việc gia hạn sử dụng toàn bộ thời lượng gói đã ghi. Bộ đếm nút tích lũy và tính toán trọn đời được bảo toàn. Giới hạn đại diện và tư cách thành viên khuyết tật vẫn được áp dụng. Xem [docs/CLIENT-RENEWAL.md](#guide-docs-client-renewal-md) và [docs/PANEL-GUIDE.md](#guide-docs-panel-guide-md).

### Giới hạn tốc độ và quyền truy cập

Ghi đè tải xuống/tải lên chấp nhận KB/s, MB/s hoặc Mbps. Trống kế thừa cài đặt gửi đến; số không có nghĩa là không giới hạn theo hướng đó. Bộ nhớ sử dụng 1024 byte KB/s, trong khi Mbps có nghĩa là megabit thập phân. MB/s của giao diện người dùng sử dụng byte dựa trên 1024: **3 MB/s = 24 Mib/s ≈ 25.17 Mbps**. Giá trị tốc độ được làm tròn thành ít nhất 1 KB/s khi dương.

Giới hạn nguồn-IP tính các địa chỉ hiển thị, không tính các thiết bị vật lý đằng sau một NAT. Giới hạn phiên và ngang hàng phụ thuộc vào giao thức. WireGuard/AmneziaWG đưa ra các cấu hình thiết bị riêng biệt. Các giới hạn được hỗ trợ được thể hiện dưới từng hình thức; giới hạn phiên/IP của nút là cục bộ đối với mỗi nút.

## Quản trị viên và đại diện

Quản trị viên ban đầu là chủ sở hữu bảng điều khiển được bảo vệ. Vai trò quản trị viên và cấp phép tùy chỉnh xác định hoạt động; nhiệm vụ nhóm/inbound xác định phạm vi của họ. Cơ sở dữ liệu nhạy cảm với chủ sở hữu, hoạt động xác thực và thực thi được bảo vệ riêng biệt. Quyền cài đặt bảng điều khiển rõ ràng sẽ mở ra trang cài đặt được phép hoàn chỉnh, bao gồm Telegram, LDAP, chứng chỉ và cài đặt dịch vụ.

Các tài khoản đại diện mới sử dụng vai trò kế toán dựa trên mức tiêu thụ và phạm vi. Các tài khoản trả trước hiện tại vẫn giữ nguyên quy tắc thanh toán của riêng mình. Các khoản trợ cấp cập nhật, xóa và đặt lại mức sử dụng là riêng biệt. Gia hạn thủ công yêu cầu cả quyền cập nhật và đặt lại với phạm vi hẹp hơn. Chuyển quyền sở hữu bảo toàn thông tin xác thực của khách hàng và được giới hạn ở những chủ sở hữu đủ điều kiện. Người đại diện đã hết trợ cấp vẫn phải tuân theo chính sách ngắt kết nối đã định cấu hình.

Mỗi tài khoản đã đăng nhập có thể quản lý trình xác thực của riêng mình trong **Bảo mật tài khoản**. Việc đăng ký yêu cầu mật khẩu hiện tại và mã dùng một lần hợp lệ. Người quản lý có thể yêu cầu đăng ký hai yếu tố cho người đại diện; đang chờ đăng ký chỉ cho phép bảo mật tài khoản và đăng xuất. Bí mật và liên kết đăng ký phải được coi là thông tin xác thực.

## Nút đa vị trí

Một bảng điều khiển trung tâm quản lý các tác nhân định vị chuyên dụng qua HTTPS đã được xác minh bên ngoài. Một nút được ghép nối với một bảng điều khiển. Cài đặt tác nhân trên một máy chủ vị trí riêng biệt, sau đó chọn các lõi cần thiết trong hộp thoại Lõi của nút; cài đặt tác nhân ban đầu không kích hoạt lõi VPN. Ủy quyền quản lý nút bằng **Quản lý nút và vị trí**. Người đại diện không thể nhận được khoản trợ cấp cơ sở hạ tầng này.

Thăm dò đại lý và trang Nút hiển thị làm mới mỗi giây. Chẩn đoán máy chủ được làm mới riêng biệt, thông thường cứ 5 giây một lần. Ảnh chụp nhanh không thay đổi tránh việc viết lại bảng khách hàng; cấu hình đã thay đổi sẽ điều chỉnh các lõi bị ảnh hưởng. Cài đặt/gỡ bỏ lõi, kiểm soát thời gian chạy và chỉnh sửa cấu hình hiển thị tiến trình và xác nhận liên tục.

Tài khoản giữ lại một hạn ngạch trung tâm và đăng ký trên nhiều địa điểm. Báo cáo tích lũy được chấp nhận không được lập hóa đơn hai lần. Các thay đổi lan truyền không đồng bộ; lưu lượng trên chuyến bay và các địa điểm đồng thời có thể vượt quá hạn ngạch trong thời gian ngắn. Dữ liệu nút trực tuyến sẽ trở nên cũ sau 35 giây. Mất hợp đồng quản lý trong 90 giây sẽ dừng mặt phẳng dữ liệu VPN trong khi vẫn giữ lại bộ đếm; một ảnh chụp nhanh hợp lệ mới sẽ khôi phục dịch vụ. Xem [docs/NODES.md](#guide-docs-nodes-md) và [docs/NODES.fa.md](#guide-docs-nodes-md).

## Yêu cầu hệ thống

Cần có Linux amd64 (x86-64) hoặc arm64 (aarch64), quyền truy cập root, Bash và hệ thống systemd đang chạy. Ubuntu 24.04 và Debian 13/12 là các mục tiêu triển khai được đề xuất. Các đặc quyền mạng máy chủ và các mô-đun dành riêng cho giao thức vẫn cần thiết. Việc cài đặt bảng điều khiển thành công không chứng nhận mọi giao thức trên mọi bản phân phối, kernel hoặc VPS. Xem [table.md](#guide-table-md).

Thư mục cài đặt tiêu chuẩn là `/opt/vpn-ui`. Tệp thực thi được cài đặt giữ nguyên tên tương thích `/opt/vpn-ui/vpn-ui-amd64` trên cả hai kiến ​​trúc. Tên tệp cốt lõi được gói theo kiến ​​trúc thực tế của chúng. Nút sử dụng `/opt/vpn-ui-node` và dịch vụ systemd của riêng nó.

## Cài đặt hoặc cập nhật trực tuyến

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Lệnh tương tự cập nhật cài đặt tiêu chuẩn hiện có trong khi vẫn giữ lại cơ sở dữ liệu và cài đặt đăng nhập. Sao lưu trước. Các bản cài đặt mới sẽ in thông tin xác thực, cổng và đường dẫn web ngẫu nhiên. Mở URL chính xác bằng lược đồ HTTP/HTTPS đã in và thay thế địa chỉ nghe như `0.0.0.0` bằng địa chỉ có thể truy cập của máy chủ. Cài đặt mới sử dụng HTTP cho đến khi TLS được định cấu hình.

Đối với nút được ghép nối hiện có, hãy tải xuống và chạy trình cài đặt của nút đó; chọn cài đặt/cập nhật từ menu. Việc ghép nối và bộ đếm hiện tại được giữ nguyên:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Nút mới phải sử dụng lệnh ghép nối được tạo trong bảng trung tâm. Menu nút cũng cung cấp trạng thái, bắt đầu, dừng, khởi động lại, nhật ký gần đây và xác nhận xóa. `--install` giữ đường dẫn cập nhật trực tiếp không có menu. Xem [management-cli-plan.md](#guide-management-cli-plan-md).

## Cài đặt và cập nhật ngoại tuyến

Tải xuống tệp nhị phân phù hợp với kiến trúc, `install-offline.sh` và `SHA256SUMS` từ [bản phát hành ổn định](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0). Chuyển chúng lại với nhau và xác minh các tệp có sẵn trước khi cài đặt:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

Câu hỏi tiên quyết tùy chọn apt mặc định là **Không**, bao gồm cả EOF. Không giữ cài đặt bảng điều khiển cục bộ; Có yêu cầu kho lưu trữ apt có thể truy cập. lỗi apt được báo cáo và quá trình cài đặt cục bộ vẫn tiếp tục. Cài đặt trước hoặc chuyển riêng các gói hệ điều hành và mô-đun hạt nhân cần thiết. Các bản cập nhật bảo vệ cơ sở dữ liệu, thông tin đăng nhập và cài đặt TLS, đồng thời giữ các bản sao lưu khôi phục riêng tư.

Trình cài đặt ghi lại `VPNUI_OFFLINE=1`, vô hiệu hóa tải xuống gói tự động, tra cứu IP công cộng và cập nhật dữ liệu địa lý. Lưu lượng VPN vẫn hoạt động; cập nhật thủ công, phát hành/gia hạn WARP và ACME vẫn cần internet. Để cài đặt nút ngoại tuyến, hãy sử dụng nhị phân nút phù hợp và `install-node.sh` với các tùy chọn ghép nối của nó. Xem [docs/OFFLINE-INSTALL.md](#guide-docs-offline-install-md).

## Di chuyển sao lưu PasarGuard

Trước tiên hãy cài đặt bảng đích tương thích. Tài khoản VPN và thư đến của nó phải trống; cài đặt web/TLS của bảng điều khiển hiện có được giữ nguyên. Chạy:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

Chọn tiếng Ba Tư hoặc tiếng Anh và cung cấp đường dẫn ZIP dự phòng tuyệt đối. Gói di chuyển chứa các tập lệnh và cấu hình chứ không phải một bảng nhị phân khác. Cần có Python 3 và giải nén. Để chuyển đổi ngoại tuyến, hãy chuyển và giải nén `vpn-ui-auto-migration.zip`, sau đó chạy trực tiếp `migrate.sh` của nó với đường dẫn sao lưu.

Danh tính tài khoản được hỗ trợ, quyền sở hữu của quản trị viên, nhóm/bài tập, máy chủ, băm mật khẩu và siêu dữ liệu tương thích đăng ký đều được nhập. Sử dụng mật khẩu quản trị viên trước đó; băm không thể tiết lộ mật khẩu văn bản gốc. Các nút PasarGuard không được nhập. Miền/IP đã thay đổi yêu cầu cập nhật địa chỉ cơ sở đăng ký và kiểm tra các điểm cuối đã xuất. Xem lại cấu hình đã chuyển đổi và kiểm tra các giao thức bạn thực sự sử dụng. Xem [migration/INSTALL-MIGration.fa.md](#guide-migration-install-migration-fa-md).

## Vận hành, sao lưu và phục hồi

```bash
sudo vpn-ui
systemctl status vpn-ui --no-pager
journalctl -u vpn-ui -n 100 --no-pager
```

Sử dụng chi tiết đăng nhập riêng tư được in hoặc menu quản lý để khôi phục quyền truy cập. Dừng dịch vụ trước khi sao chép các tệp SQLite và giữ lại các sidecar WAL/SHM hoặc tạo một bản sao lưu SQLite nhất quán. Bảo quản tài liệu TLS, ghi đè dịch vụ và cơ sở dữ liệu nút một cách an toàn. Việc thiết lập lại hoặc gia hạn lưu lượng truy cập không phải là khôi phục cơ sở dữ liệu. Gỡ cài đặt sẽ xóa dữ liệu; kiểm tra xác nhận của nó trước khi tiếp tục. Xem [accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md) và [SECURITY.md](#guide-security-md).

## Phát hành tài sản

| Tập tin | Mục đích |
| --- | --- |
| `vpn-ui-amd64` | Bảng điều khiển trung tâm đầy đủ cho Linux x86-64 |
| `vpn-ui-arm64` | Bảng điều khiển trung tâm đầy đủ cho Linux aarch64 |
| `vpn-ui-node-amd64` | Tác nhân định vị chuyên dụng cho Linux x86-64 |
| `vpn-ui-node-arm64` | Tác nhân định vị chuyên dụng cho Linux aarch64 |
| `install-offline.sh` | Trình cài đặt/cập nhật bảng điều khiển cục bộ có hỗ trợ khôi phục |
| `install-node.sh` | Menu cài đặt, cập nhật và quản lý nút |
| `vpn-ui-auto-migration.zip` | Tập lệnh và cấu hình chuyển đổi PasarGuard |
| `SHA256SUMS` | Tổng kiểm tra SHA-256 cho bảy tạo phẩm có thể tải xuống ở trên |

## Xây dựng, thử nghiệm và tài liệu

```bash
git clone --recurse-submodules https://github.com/admin6501/vpn-ui.git
cd vpn-ui
./build.sh --help
./build.sh
```

Sử dụng chuỗi công cụ Go từ `go.mod` và các mô-đun con/bản vá bảo mật được ghim. Bản phát hành đầy đủ phải xây dựng lõi, phần phụ trợ và tất cả dữ liệu địa lý; các gói bị bỏ qua tạo ra các tệp nhị phân phát triển. Việc xây dựng yêu cầu các phần phụ thuộc trực tuyến, chuỗi công cụ C và các công cụ xây dựng phụ trợ, bao gồm cả Docker nếu cần. ACME cần internet ngay cả khi có gói ứng dụng khách của nó.

Quy trình phát hành xác thực cả kiến ​​trúc gốc, hành vi cấp phép và tính toán tập trung, đường dẫn dữ liệu Xray/nút thực, cài đặt/cập nhật ngoại tuyến và hành vi trình duyệt bằng các ngôn ngữ được hỗ trợ. Ma trận phân phối/giao thức Incus riêng biệt yêu cầu máy chủ VM và Internet đặc quyền được chuẩn bị sẵn; sự hiện diện của nó không phải là bằng chứng cho thấy mọi mục nhập ma trận đều được chạy lại. Xem [test_unit/README.md](#guide-test-unit-readme-md), [docs/INDEX.md](#documentation), [api-reference.md](api-reference.md) và [.github/workflows/release.yml](.github/workflows/release.yml).

## Giấy phép

[GPL-3.0](LICENSE). Dự án ban đầu và thông báo của bên thứ ba vẫn còn nguyên. README được cung cấp/mô-đun con mô tả các thành phần của riêng chúng; sử dụng hướng dẫn của nĩa này để lắp đặt và vận hành bảng điều khiển.


## Bot bán hàng Telegram

Có thể cài bot Telegram tùy chọn để bán và quản lý dịch vụ VPN-UI cùng ví trên Ubuntu hoặc Debian. Cài mới tạo cơ sở dữ liệu cục bộ và không nhập dữ liệu Cloudflare. [Hướng dẫn bot](#guide-telegram-bot-readme-sales-bot-md).

Bot bán hàng riêng dùng tiếng Ba Tư, hỗ trợ nhiều bảng điều khiển, danh mục, gia hạn cộng dồn và chuyển dịch vụ tùy chọn. [API](api-reference.md#representative-and-bot-integration), [hướng dẫn chuyển](#guide-docs-bot-location-migration-fa-md).

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

<!-- embedded-guides -->
<a id="documentation"></a>
## Tài liệu và hướng dẫn

<a id="guide-docs-panel-guide-md"></a>
<details>
<summary>Operating VPN-UI v1.0.0</summary>

This guide describes the first stable release of `admin6501/vpn-ui`. Start with the
[installation guide](README.md), then use the exact URL and credentials printed by the installer.
The [documentation index](#documentation) links protocol-specific references and historical designs.

## First login and branding

Use a publicly trusted HTTPS certificate or a trusted private CA before pairing remote nodes.
Set your own password and enroll your authenticator in **Account security**. Preserve recovery
material privately. Initial random credentials, the listen port and web base path are independent.
A browser 403 does not by itself prove intrusion: inspect reverse-proxy rules, request origin and
server logs rather than disabling authentication or origin checks.

In **Panel settings**, set the brand name. Panel titles, login/Overview, subscription presentation
and other brand-aware controls use that value; protocol identifiers, executable names, download
filenames and the project's attribution keep their technical names. Choose one of thirteen web
languages. Telegram has its own configured bot language. Installers are English; migration offers
Persian and English. See [translation behavior](#guide-docs-translations-md).

## Inbounds, users and groups

1. Install the required core on the central server or selected node. IPsec is selectable and is a
   shared dependency for L2TP/IKEv2. Kernel protocols also need suitable host modules.
2. Add an inbound with its listener, port/transport, external endpoint and location. A group does not need to exist yet; the listener starts with no accounts, including after a cipher change or clone. Verify port
   availability and firewall rules. Moving an existing inbound between hosts is not supported.
3. Create an account in **Users** and assign its groups/inbounds. Accounts have one identity and
   shared quota across their memberships; memberships have separate access switches.
4. Open **Info** or the subscription page, download the appropriate client profile and test an
   actual connection. For External Proxy, verify the advertised endpoint, port and label.

Deleting an inbound removes its group links; it keeps accounts, subscription identities and their
usage. Recreating the same name/port creates a new listener identity. Add that replacement to the
existing group explicitly to restore its users; matching a name never grants access automatically.

Groups are reusable access assignments. Edit group membership instead of duplicating credentials
for every location. Administrator scope and representative ownership still restrict assignments.
Two distinct accounts can share a Sub ID and appear in one subscription, but remain distinct
identities with separate quota/state. Use a single account with multiple memberships for a shared
quota. A subscription token is a credential: never publish screenshots containing complete links,
UUIDs, passwords, private keys or QR codes.

## Client ownership

New clients created by a super administrator record that administrator as owner. A super administrator can transfer ownership from the Users page to another super administrator or an eligible representative. Admin-to-admin transfer preserves usage, credentials, subscription, status and memberships; representative billing rules still apply. Transfer owned clients before deleting their administrator.

Older administrator-created clients may lack creator records. The panel shows the default owner for those accounts and cannot infer the original creator; assign the correct owner manually if needed.

## Reading status and usage

A checked **Enabled** switch records the administrator's intent. Effective access additionally
requires an enabled membership/inbound, available quota, a valid expiry, permitted owner policy
and an available runtime/location. Thus an account can be enabled but its subscription unavailable.
When a representative runs out of allowance, the configured blocking policy still applies; a
customer switch does not automatically override the representative's allowance.

Overview counts accounts, while inbound lists describe memberships/services. They need not show
the same count. Expired/exhausted views include accounts whose finite time or traffic is finished.
Usage is upload plus download at the panel's accounting layer. Tunnel/interface/provider meters
can also include encryption, encapsulation, retransmissions and both legs of a forwarded flow.
A discrepancy with a tunnel menu alone is not proof of a panel accounting loss.

Info separates measured per-inbound traffic from any historical unattributed remainder. Upgrading
cannot reconstruct source inbounds from old account-only totals. This remainder can occur with
any protocol; it is not another hidden user's traffic. Preserve a consistent backup before
repairing records, and compare newly measured traffic separately from historical consumption.
Lifetime/representative accounting and current-period traffic are different counters.

Native restore and upgrade preserve shared account counters, including accounts without a
legacy home inbound or with no memberships. Deleting an Xray outbound changes its configuration
without resetting client traffic. If an older migration already deleted a shared counter, compare
a matching backup before restoring usage; an upgrade alone cannot recreate the lost history.

## Renewing and resetting a customer

Use **Users → three-dot menu → Renew**. This clears current upload/download for the account and
its memberships, restarts the complete recorded package duration from now and enables the account.
Unknown old package durations prompt for days. A time-unlimited account stays time-unlimited;
a traffic-unlimited account keeps that property. Credentials, quota, access assignments, device
keys, peer addresses and the subscription URL are preserved. Lifetime/node billing cursors remain.
See [full renewal and permission rules](#guide-docs-client-renewal-md).

**Reset traffic**, also available beside quota in the client editor, clears current usage only;
it does not restart expiry or deliberately disabled access. **Freeze** pauses remaining days;
unfreeze restores the remaining time rather than a fresh full package. Automatic renewal is a
separate policy and is not switched on by manual Renew.

## Speed, addresses and devices

Client download/upload overrides inherit the inbound value when empty; zero is unlimited.
Positive rates are stored in 1024-byte KB/s. MB/s uses 1024-based bytes; Mbps is decimal bits.
For example, 3 MB/s is 24 Mib/s, approximately 25.17 Mbps. The restrictive active policy governs
shared account pacing. Threshold-based throttling follows current-period usage and resets with it.

Source-IP limits count visible addresses, not physical devices behind NAT. Device/session limits
vary by protocol and appear in its form. WireGuard and AmneziaWG assign individual device keys
and profiles; copying the same profile shares the same peer. Keep a GRE router's outer endpoint
reachable through its original gateway before routing the default through the tunnel. Enter each
peer's public IP in the client editor when pinning it. Plain GRE is not encrypted.

## Representatives, administrators and nodes

The initial administrator is the protected owner. Roles/grants govern operations and their
scope; explicit panel-settings access includes its permitted settings subsections. Representatives
have separate user-update and usage-reset rights; manual renewal needs both. Consumption-based
accounts retain lifetime consumption, while existing prepaid billing follows its package rules.
Two-factor requirements are enforced per signed-in account, including required enrollment.

Nodes are dedicated agents paired to one central panel. Their initial installation enables no
VPN core. Install selected cores from the node card, then add location inbounds and assignments.
Poll/page refresh is one second; diagnostics normally refresh every five seconds. Commands remain
pending until acknowledged. Counters survive updates. Online reports are stale after 35 seconds;
a management lease lost for 90 seconds stops the data plane. See [Nodes](#guide-docs-nodes-md).

## Time, backups and recovery

In the panel's time-location setting, use the IANA name `Asia/Tehran`. The default `Local` means
the server process's local zone. The server OS, panel scheduler and browser calendar can use
different time zones; check each clock instead of assuming that changing one rewrites stored
Unix timestamps. On the host, `timedatectl` shows OS configuration. A Unix expiry stores an instant,
not a timezone; changing its display zone must not add extra subscription time.

Use a consistent SQLite backup or stop the service before copying database files; retain relevant
WAL/SHM sidecars. Back up TLS files, systemd overrides and node databases privately. Do not restore
an old node counter database onto an already accepted central record. After an update, verify
login, settings, one real connection per deployed protocol, subscription rendering and node status.

For diagnosis use `systemctl status vpn-ui --no-pager` and
`journalctl -u vpn-ui -n 100 --no-pager`; node service names end in `-node`.
The [unlisted-user checker](scripts/check-unlisted-xray-users.py) compares configured identities;
a zero result is not a complete host compromise assessment. Inspect live runtime and host access
separately. No database-only check can certify an entire server clean.

## Xray outbound traffic and tests

The Outbounds table shows upload and download on separate lines. Narrow screens scroll the
table horizontally; traffic and IPv6 addresses remain inside their columns. A successful
connectivity test remains successful when the optional exit-address probe cannot answer.

## Finding settings and actions

The [panel option reference](#panel-options) lists English and Persian labels,
form fields and source templates. The panel shows controls according to the
signed-in account, protocol, configuration and execution location.

| Area | Where to work |
| --- | --- |
| Overview | Service and Xray status, resources, network, and account counts |
| Users | Account details, memberships, profiles and QR codes, ownership, renewal, traffic reset, freeze and bulk actions |
| Inbounds and groups | Listeners, credentials and protocol options, external endpoints, location, connection settings and reusable group assignments |
| Admins and resellers | Management accounts, roles, access scope and sign-in controls |
| Nodes and cores | Node enrollment and status, configuration, core availability and runtime controls |
| Account security | Credentials, two-factor authentication, trusted devices and device PIN controls |
| Panel settings | General settings, service, security, SSL, Telegram, subscription service, subscription JSON and subscription page |
| Xray configuration | Basic and advanced settings, outbounds, DNS, FakeDNS, routing, balancers and reverse |
| Activity | Logins, expired clients, pending payments, low quota and validity, automatic renewals, connections, trash, changes, app downloads and balancer status |

### Trusted devices

Open **Account security** to trust the current device and set its PIN.
Manage auto-lock, change or reset the PIN, and revoke trust from the device list.
The owner can control the trust period, allowable idle times, whether users may
disable auto-lock, and whether a new trust period applies to existing devices.

### Speed units and Fair Usage

Client speed fields accept `KB/s`, `MB/s` and `Mbps`. A blank client override
inherits the inbound setting, and a zero override is unlimited. Switching units
converts the configured rate. One MB/s equals eight Mbps.

Fair Usage applies to unlimited-data accounts with a positive threshold and
positive upload and download rates. After the threshold, the lower active limit
applies in each direction. The client editor can show the policy on the
subscription page.

### Telegram and appearance

Use Telegram settings for the bot language, backup and report schedule,
usage and validity notices, branding and support contact. Use the individual
client's controls to link or disconnect their Telegram account. The separate
[sales bot guide](#guide-telegram-bot-readme-sales-bot-md) covers the sales bot.

The theme switch offers Light, Dark and Ultra Dark. The web and management
bot languages are configured separately.

</details>

<a id="guide-docs-nodes-md"></a>
<details>
<summary>Dedicated VPN-UI nodes</summary>

**Stable release:** v1.0.0. Update the central panel and each agent to use the complete current node UI. Each agent pairs to one panel. See the [panel guide](#guide-docs-panel-guide-md) for account state, permissions and renewal.

One central panel can manage separate location servers. Accounts, owners, quotas,
subscription tokens and representative limits stay in the central database.
Assign the same account to inbounds on several nodes to publish those locations in
one subscription and use one shared quota.

Node management is shared infrastructure access: it allows managing all nodes,
cores and their configurations. Only the main administrator can grant or revoke
`manageNodes` through the administrator form. It does not grant central administrator
management, panel database export/restore, or host reboot. Representatives cannot
obtain this permission through their stored administrator mask.

## Setup

1. Update the central panel using `vpn-ui` → Update, or run `deploy.sh` from this repository.
2. Use an HTTPS panel URL with its exact web path. A publicly trusted certificate
   works without Cloudflare; DNS validation is optional. For a private certificate,
   pass its trusted CA certificate with `--ca-file` on the node.
3. As the main administrator or an admin granted **Manage nodes and locations**, open **Nodes / locations**, add a name and the
   node's public IP or hostname, and copy its installation command.
4. Run the copied command as root on a separate location server. It installs the
   agent and systemd service. No VPN core is extracted, installed or started yet.
5. In the central node card, open **Cores**, select the cores you need, and click
   **Install selected**. The agent receives the request on its next poll. Watch
   the actual installation steps/status; a queued command is not a completed setup.
6. Add an inbound, choose its **Server / location**, then assign accounts to it.
   Existing inbounds cannot be moved between hosts. Create another inbound on the
   destination and attach the same accounts instead.

The installer optionally asks Yes/No before installing apt prerequisites. Answer
No to keep installation local. Kernel VPNs still require the matching kernel
modules, networking utilities and privileges. If provisioning requests a reboot,
reboot the **node**, not the central server. The agent does not reboot automatically.

## Cores and protocols

The agent reuses the panel's data-plane implementations: Xray-native protocols,
OpenVPN, L2TP, PPTP, OpenConnect, SSTP, IKEv2, kernel WireGuard, AmneziaWG, GRE,
MTProto and the built-in SSH proxy. The embedded RADIUS service is an internal VPN dependency. It can be controlled or disabled separately; selecting it restores the built-in service rather than installing an external daemon.

Selecting a core installs that core and its required dependencies. Xray and
geodata are also extracted when another VPN core needs routing/accounting. This
never selects every unrelated core. The agent binary carries bundled assets, so
its download size does not describe which cores are installed on disk.

IPsec is also selectable on both the central and node core-installation dialogs.
It installs the shared strongSwan engine; L2TP and IKEv2 still bring this dependency
automatically. Removing an explicit IPsec selection retains the engine while
another installed core needs it.

Kernel support depends on the node's OS/kernel. An implementation being available
in the panel does not guarantee that its kernel modules are available on every VPS.

## Offline installation and updates

Copy the architecture-matching release asset (`vpn-ui-node-amd64` or
`vpn-ui-node-arm64`) and `install-node.sh` to the location server. Verify the
release checksums before copying. Then run:

```bash
bash install-node.sh --binary ./vpn-ui-node-arm64 \
  --panel-url 'https://panel.example.com/YOUR_WEB_PATH/' \
  --pair-token 'TOKEN_COPIED_FROM_THE_CENTRAL_PANEL'
```

For x86-64, replace the binary name with `vpn-ui-node-amd64`. Answer No to the apt
question on an offline host. Central-panel connectivity is still necessary: this
means installation without downloading assets, not operation without management.

For an existing paired node, update with `bash install-node.sh --binary ./vpn-ui-node-arm64`.
The agent configuration, database and cumulative counters are retained. Do not
remove the agent database or reuse it for a different node. A fresh reinstall
needs a new node record; attach accounts to new inbounds rather than resetting
accepted counters on an existing record. Back up `/opt/vpn-ui-node` securely.

## Uninstall a location server

On the **node server**, run:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh) --uninstall
```

Answer Yes to confirm; No or EOF cancels. `--yes` confirms a scripted removal.
The installer stops/disables the node service, cleans the cores it installed,
then removes `/opt/vpn-ui-node` and the node systemd unit/drop-ins. Pairing credentials,
the local database and local binaries are removed. Cleanup failures retain the agent
files for diagnosis/retry. OS packages and host files of unknown provenance are kept;
recorded host configuration changes are restored where their backups are available.
A server with a central panel installation or symlinked node data is refused.

For offline removal, supply a **current** architecture-matching node binary:

```bash
bash install-node.sh --uninstall --binary ./vpn-ui-node-arm64
```

Older installed agents need the new cleanup command; the installer downloads a verified
current agent when necessary, or uses `--binary`. Removal does not need a live central
panel connection. The central node record remains and becomes offline; remove its
inbounds and then the node record from the central panel if retiring the location.
A fresh installation needs a new pairing record as described above.

## Connection and accounting

The node polls the central panel every second over verified TLS. Host diagnostics
refresh separately, normally every five seconds, so slow system probes cannot
delay command receipt. Meter-only heartbeats keep their cumulative reporting and
speed-threshold updates without rewriting unchanged client tables. The visible
Nodes page refreshes every second and avoids
overlapping list requests. Changes reconcile the affected VPN cores and Xray
routing, rather than restarting every unrelated protocol. No inbound
node management port, SSH password or remote admin login is needed. Allow the
panel's HTTPS port outbound and each configured VPN port inbound on the node.
Pairing codes expire after 15 minutes and can connect only one agent. Ordinary
node lists contain neither the agent token nor pairing credentials.

Cumulative reports and their sequence numbers persist in SQLite. Central billing
and accepted counters commit in one transaction, so retrying a lost response does
not bill the same bytes twice. Each location receives its account's remaining
shared quota. Bytes transferred after the last acknowledged report are deducted
from that local budget too. Different traffic multipliers within one node use the
highest active multiplier for that account, conservatively.

Shared quota and disable changes propagate at the polling interval; traffic
already in flight and concurrent use across locations can exceed a limit before
the next update. IP/session limits operate per node, not as a globally atomic
cross-server session lock. Online counts deduplicate account identities and stop
using stale node reports after 35 seconds.

If the agent cannot refresh its management lease for 90 seconds, it disables
admission and stops its VPN data plane while keeping counters. A fresh valid
snapshot restores service. This prevents a disconnected node serving indefinitely
with old quota/permissions; it also means a prolonged central outage interrupts
node service.

## Troubleshooting

```bash
systemctl status vpn-ui-node --no-pager
journalctl -u vpn-ui-node -n 100 --no-pager
```

Check the central node card's last error, core status and provisioning steps.
Use the exact HTTPS URL and web path. A certificate error requires a correct
certificate or trusted CA, not disabling TLS verification. A private CA supplied
at install time is copied to `/opt/vpn-ui-node/panel-ca.crt`.

The release workflow tests actual TCP forwarding through a selected Xray core and
returning those bytes to central quota accounting. Other protocol and kernel
implementations share the existing runtime; every kernel protocol has not been
live-tested on every supported distribution.

## Runtime controls and configuration

Update both the central panel (`deploy.sh`) and each existing node (`install-node.sh`, run again without pairing options). Existing node credentials, users and counters are retained. Older agents show an update notice and the new buttons stay disabled.

The Nodes page provides **Start**, **Stop** and **Restart** for the node's VPN services. The management agent stays connected, so a stopped location can be started remotely. Requests are persistent and remain pending until acknowledged by the agent. Start and Reconnect also enable the node. Reconnect queues a start request; it cannot bypass an unavailable network path. The agent keeps retrying after the 90-second lease expires and resumes automatically when a valid snapshot arrives.

**Core configuration** reuses the main panel editors. Xray opens the same graphical settings page (basics, routing, outbounds, DNS, reverse, balancers and advanced JSON), scoped to the selected node. Other cores open the same CodeMirror file editor: select the file, edit and choose **Save and apply**. Provider accounts, panel-managed outbound tunnels and outbound tests/traffic controls remain local-panel features and are not offered in the node editor. Changes are stored on that node and survive configuration regeneration and restart. **Reset** restores generated defaults. Xray edits are checked using the node's own binary and geo files; other cores use the same validation and rollback mechanisms as local core settings. Errors are returned in the configuration dialog.

Full file overrides for non-Xray cores replace generated configuration: later user/inbound changes may require resetting the override. Kernel-configured and built-in cores expose their assigned inbounds as JSON configuration targets in this same editor. Those edits are validated and stored centrally; generated account credentials, quota and subscription tokens are preserved. Start the node before applying an edit. Reading configuration is available while stopped.

Each installed core has its own Start, Stop, Restart, Configuration and Remove controls in the Cores dialog. Stop switches persist on the node, including across routine syncs and agent restarts. Remove keeps central inbounds, accounts and usage; reinstalling restores them. Uninstall progress and errors are reported by the agent. SSH/RADIUS are compiled into the agent, so removing them disables the feature rather than shrinking the binary. Shared dependencies cannot be stopped while active dependent cores need them; remove dependent cores before removing Xray. Shared IPsec services may affect more than one protocol.

Xray templates must preserve the reserved API inbound, API routing and traffic counters used for central accounting. The node validates a generated candidate before replacing the active template. Editing an `inbound-N.json` target changes only that inbound's listener, protocol and transport settings; clients stay under central account management. Reset applies to daemon-file overrides, not direct inbound edits.

The node installer uses English for all prompts, status messages and errors.

Run `bash install-node.sh` without arguments (or with `--menu`) for the interactive
node menu: install/update, status, start, stop, restart, recent logs and uninstall.
Uninstall still asks for confirmation. Copied pairing commands and commands with
`--binary` keep running directly without opening the menu. For a direct download
update without the menu, use `bash install-node.sh --install`.

In the node Xray editor, Advanced → Final node configuration displays the actual generated runtime file with enabled node inbounds. This view is read-only; edit managed inbounds using their forms and core settings using the template. It requires an updated node agent and an existing runtime file.

### Installing AmneziaWG

AmneziaWG needs a kernel module built for the node's running kernel. Its first
installation can take several minutes to download missing DKMS/compiler/header
packages and compile the module. The node core dialog shows prerequisite and
build steps, expandable command logs, and a reboot warning when required.
Already installed packages are reused, and package indexes are refreshed once
for that prerequisite batch. Existing node services keep running during an
additional core installation; central admission/quota updates and lease expiry
continue to apply. A fresh node starts its data plane after setup finishes.
Update the node agent as well as the central panel to receive these changes.

Removing a core pauses/stops that core while the node scheduler and unrelated
services stay active. Dependencies such as Xray/RADIUS still cannot be removed
while dependent installed cores need them. Quota synchronization and the central
lease continue during background removal. If an inbound/client update fails,
inspect the local node journal: `journalctl -u vpn-ui-node -n 100 --no-pager`.
The central report distinguishes connection, snapshot and core-start failures
and does not include configuration bodies or credentials.

### Reused inbound tags and report conflicts

The agent retains inactive inbound rows to preserve final cumulative meters.
When a new central inbound reuses an old tag, synchronization now releases that
tag from the retired local row inside the snapshot transaction. It keeps the
central routing tag, inbound IDs, client credentials and counters intact, and
also supports tag swaps between existing IDs. Updating the existing agent repairs
this conflict on its next valid snapshot; its database/configuration are retained.

The central panel records counter identities when issuing their scoped snapshot,
so removing an assignment before its first report does not reject its final meter.
Legacy unknown zero counters are ignored without granting permission for later
positive counters. Foreign positive usage and counter regression remain rejected.
The journal distinguishes HTTP 409 codes `counter_out_of_scope`,
`counter_regressed`, `sequence_gap` and `invalid_report`. Update both the panel
and agent for these diagnostics and counter-history handling.

</details>

<a id="guide-docs-offline-install-md"></a>
<details>
<summary>نصب آفلاین / Offline installation</summary>

**First stable release: v1.0.0.** The release contains four Linux binaries (panel and node, each amd64/arm64), two installers, the migration ZIP and `SHA256SUMS`. Check the architecture before choosing a binary; the installed panel compatibility filename ends in `-amd64` on both architectures. The agent installer opens a management menu when run without arguments; use `--install` for direct scripted update. See [all assets](README.md#release-assets).

## فارسی

باینری `vpn-ui-amd64` و اسکریپت `install-offline.sh` را از ریلیز رسمی **admin6501/vpn-ui** روی یک
دستگاه دارای اینترنت دانلود کنید و کنار هم روی سرور کپی کنید. `SHA256SUMS` اختیاری است، ولی برای
کنترل صحت انتقال پیشنهاد می‌شود. باینری باید از منبع مطمئن باشد: اسکریپت آن را با دسترسی root اجرا
می‌کند.

```bash
sudo bash install-offline.sh ./vpn-ui-amd64
```

پیام‌ها و پرسش‌های نصب آفلاین همیشه انگلیسی هستند. گزینهٔ قدیمی `--lang` برای سازگاری پذیرفته می‌شود، ولی زبان پیام‌ها را تغییر نمی‌دهد.

Linux amd64 یا arm64، Bash، systemd فعال و ابزارهای پایهٔ سیستم (از جمله coreutils و awk) لازم‌اند. باینری
شامل Xray، هسته‌های قابل‌حمل و داده‌های عمومی، ایران و روسیه است. برای برخی پروتکل‌ها، nftables،
iproute2، هدرهای کرنل/DKMS یا ماژول‌های WireGuard/AmneziaWG/PPP باید از قبل فراهم شوند. نصب پنل با
دو فایل انجام می‌شود؛ این دو فایل جایگزین بسته‌های سیستم‌عامل نیستند. آن بسته‌ها را قبل از محدود شدن
اینترنت نصب کنید یا بسته‌های مناسب همان توزیع و تمام وابستگی‌ها را جداگانه آفلاین منتقل کنید. برای
راه‌اندازی هسته‌ها صفحهٔ هسته‌ها را بررسی کنید؛ شکست مرحلهٔ پیش‌نیاز را نادیده نگیرید.

اسکریپت پیش از مرحلهٔ apt یک سؤال Yes/No می‌پرسد. با No (پیش‌فرض، از جمله ورودی بسته/EOF) هیچ
دانلودی انجام نمی‌شود. با Yes مخازن apt به‌روزرسانی و پیش‌نیازهای میزبان نصب می‌شوند؛ این مرحله
اینترنت لازم دارد. اگر مخزن یا نصب بسته شکست بخورد، خطا گزارش و نصب محلی پنل ادامه پیدا می‌کند. این
مرحله قبل از توقف سرویس پنل است؛ بسته‌های apt جزو بازگردانی فایل‌های پنل نیستند.

`VPNUI_OFFLINE=1` در یک drop-in سرویس ثبت می‌شود تا نصب خودکار بسته‌ها، کشف IP از سرویس‌های اینترنتی
و به‌روزرسانی خودکار geodata غیرفعال شوند. این گزینه VPN را قطع نمی‌کند و فایروال مسدودکنندهٔ تمام
اینترنت هم نیست. عملیات دستی مانند آپدیت از منو، WARP یا صدور گواهی همچنان اینترنت می‌خواهند؛ در
سرور محدود آن‌ها را اجرا نکنید.

نصب جدید: رمز تصادفی و پورت/مسیر چاپ می‌شود و نسخهٔ خصوصی اطلاعات ورود در پوشهٔ بکاپ ذخیره می‌شود.
IP چاپ‌شده در حالت آفلاین ممکن است `127.0.0.1` باشد؛ در مرورگر IP عمومی سرور یا دامنه را جایگزین
کنید. برای چاپ آدرس عمومی دلخواه:

```bash
sudo env VPNUI_PUBLIC_IP=YOUR_SERVER_IP bash install-offline.sh ./vpn-ui-amd64
```

نصب تازه HTTP است. اگر TLS موجود دارید، به‌روزرسانی آن را حفظ می‌کند؛ صدور/تمدید ACME به دسترسی
اینترنت نیاز دارد.

به‌روزرسانی: رمز، دیتابیس و تنظیمات قبلی حفظ می‌شود. قبل از تغییر، سرویس متوقف و باینری، SQLite و
WAL/SHM، منو، unit و drop-in در `/opt/vpn-ui/offline-backup.*` با دسترسی خصوصی ذخیره می‌شوند. در
خطای نصب فایل‌های قبلی بازگردانده می‌شوند. اسکریپت برای مسیر استاندارد `/opt/vpn-ui` است؛ سرویس با
مسیر باینری یا دیتابیس سفارشی را رد می‌کند. برای چنین نصب‌هایی همان unit و متغیر `VPNUI_DB_FOLDER`
را نگه دارید، سرویس را متوقف کنید، از پوشهٔ دیتابیس و باینری بکاپ بگیرید، باینری را دستی جایگزین و
سرویس را دوباره اجرا کنید.

پس از نصب، `systemctl status vpn-ui` و ورود با مرورگر را بررسی کنید. برای خطا
`journalctl -u vpn-ui -n 100 --no-pager` را بخوانید. فعال بودن سرویس به معنی تست اتصال VPN نیست.

برای خروج از حالت آفلاین در نصب استاندارد، بعد از بازگشت اینترنت:

```bash
sudo rm /etc/systemd/system/vpn-ui.service.d/90-offline.conf
sudo systemctl daemon-reload
sudo systemctl restart vpn-ui
```

اگر نام سرویس سفارشی است، `vpn-ui` را با نام آن جایگزین کنید. سپس پیش‌نیازهای هسته‌های ناقص را از
صفحهٔ هسته‌ها نصب کنید. با هر اجرای مجدد اسکریپت آفلاین، drop-in دوباره ساخته می‌شود.

## English

Installer messages and Yes/No prompts are always in English.

Transfer the release's `vpn-ui-amd64` and `install-offline.sh` into the same directory, optionally
with `SHA256SUMS`. Run:

```bash
sudo bash install-offline.sh ./vpn-ui-amd64
```

Requires Linux amd64 or arm64, Bash, an active systemd system and standard utilities (coreutils/awk). The
installer asks Yes/No before optional apt installation. No (the default, including EOF) keeps
installation local without downloads. Yes refreshes apt indexes and installs host prerequisites,
requiring connectivity. apt failures are reported and local installation continues. This happens
before stopping the panel; apt package changes are not part of panel-file rollback. Portable cores
and six base/IR/RU geodata files are embedded, but OS packages/kernel modules are not. Preinstall
the prerequisites for the protocols you use (nftables, iproute2, kernel headers/DKMS,
WireGuard/AmneziaWG/PPP as applicable). Missing packages are reported instead of attempting online
installation. Check the cores page after installing the panel.

A fresh database receives random credentials. Updates preserve credentials, TLS and database
settings. Private backups under `/opt/vpn-ui/offline-backup.*` include the stopped database and its
sidecars, binary, service configuration and menu; installation errors restore previous files. Custom
binary/database locations are rejected to avoid modifying the wrong database; back up and update
these manually, preserving their service environment.

The installer persists `VPNUI_OFFLINE=1` in the service drop-in `90-offline.conf`. This disables
package-install downloads, public-IP discovery and automatic geodata updates. It does not block VPN
networking or all manual internet operations. Manual updates, WARP and ACME issuance/renewal still
need connectivity. Printed localhost URLs must be changed to the actual server address; optionally
supply `VPNUI_PUBLIC_IP` for the installation report. New installs use HTTP.

To restore automatic online operations, remove
`/etc/systemd/system/vpn-ui.service.d/90-offline.conf`, run `systemctl daemon-reload` and restart
`vpn-ui` (substitute the actual unit name on custom units). Check service logs, browser access and
actual VPN traffic; a running service alone is not a connectivity test.

## بسته‌های apt / apt package list

| Purpose / کاربرد                         | Packages                                                       |
| ---------------------------------------- | -------------------------------------------------------------- |
| Certificates, download and archive tools | `ca-certificates`, `curl`, `unzip`, `openssl`                  |
| Conversion and database tools            | `python3`, `sqlite3`                                           |
| Host networking and modules              | `iproute2`, `nftables`, `kmod`                                 |
| Base utilities and scheduled tasks       | `coreutils`, `gawk`, `cron`                                    |
| Local kernel-module compilation          | `build-essential`, `dkms`, `pkg-config`                        |
| Running-kernel packages, when available  | `linux-headers-$(uname -r)`, `linux-modules-extra-$(uname -r)` |

باینری کامل، هسته‌های قابل‌حمل را فراهم می‌کند؛ apt ابزارهای میزبان را نصب می‌کند. اسکریپت کرنل
عمومی جدید را برای جایگزینی کرنل فعلی انتخاب نمی‌کند و خودش reboot نمی‌کند. اگر بستهٔ همان کرنل
موجود نباشد، آن را گزارش می‌کند؛ بررسی ماژول‌ها و راه‌اندازی پروتکل از صفحهٔ هسته‌ها همچنان لازم
است. در توزیع بدون apt این مرحله رد می‌شود و مدیر بستهٔ همان توزیع باید پیش‌نیازها را فراهم کند.

The full binary provides portable cores; apt supplies host utilities. Only matching running-kernel
package names are considered, when present in the refreshed repository metadata. The script does not
choose a replacement generic kernel or reboot the server. Check module availability and core setup
after installing. Non-apt distributions skip this optional step.

[فهرست مستندات / Documentation index](#documentation)

## ARM64 / aarch64

برای سرور ARM64 فایل `vpn-ui-arm64` را دانلود کنید و اجرا کنید:

```bash
sudo bash install-offline.sh ./vpn-ui-arm64
```

On ARM64, download `vpn-ui-arm64` instead of `vpn-ui-amd64`. The installed path remains
`/opt/vpn-ui/vpn-ui-amd64` for menu and migration compatibility; the executable and bundled cores
are native ARM64.

## Account overview and imported subscriptions

The overview refreshes account counts every ten seconds. Deleting an inbound preserves the shared
usage of accounts served by other inbounds. Expiry remains visible when a historical traffic row
is missing; missing historical usage still requires a database backup for exact recovery.
The subscription dialog shows a copyable URL alongside the QR code. New PasarGuard migrations
enable subscriptions and inherit the destination panel certificate for an unconfigured listener.
An already enabled subscription listener retains its own TLS settings.

</details>

<a id="guide-docs-client-renewal-md"></a>
<details>
<summary>Manual client renewal — v1.0.0</summary>

Use **Users → the client's three-dot menu → Renew**. Renewal clears current
upload/download usage on the account and all its inbound memberships, starts the
original package duration from now, and enables the account. It preserves the
traffic quota, subscription ID, all credentials, devices, peer addresses, group
assignments, speed/IP/device limits, and individual inbound access switches.
An account without a time limit stays unlimited in time; one without a traffic
limit keeps unlimited traffic. Clients without an assigned inbound can also be
renewed by the main administrator.

New packages created in the Users form record their full duration separately
from their expiry timestamp. Editing the duration updates that record; ordinary
edits, first use, freezing and renewal retain it. Older packages whose original
duration is unknown ask for their days on the first renewal and remember that
answer. The automatic-renewal setting is independent and is not enabled by this
action. Renewal starts a first-use package immediately.

Lifetime accounting and cumulative core/node cursors are retained so renewing
does not erase a representative's consumption, manufacture a refund, or bill old
node traffic twice. The visible current-period upload and download start at zero.
Representative blocking and deliberately disabled inbound memberships still
apply. Renewal does not grant access to additional inbounds.

Representatives need both user-update and usage-reset grants; the narrower scope
applies. Consumption-based representatives retain their measured usage and role
limits. Native prepaid traffic renewal uses existing reset pricing (the cleared
bytes); a days-per-GB package purchases the full package to restore its duration
and cannot exceed the representative's days-per-GB allowance. Administrators do
not incur a representative balance charge. All database changes, including
billing and membership usage, commit or roll back together.

API: `POST /panel/api/inbounds/renewClient/:email` with the usual authenticated
panel session. The optional `renewalDuration` field is an integer number of
milliseconds. Supply it for a legacy timed account with an unknown period. An
existing recorded period must match any supplied value; no-expiry accounts accept
only zero. The maximum supported period is 36,500 days. Renewing preserves the
account's subscription URL and connection configuration.


For the separate sales bot, renewal is additive and edits the existing client without resetting its consumption. The customer can select another plan in the service category. See [sales bot](#guide-telegram-bot-readme-sales-bot-md), [migration](#guide-docs-bot-location-migration-fa-md) and [integration API](api-reference.md#representative-and-bot-integration). The panel `renewClient` operation described above has different reset semantics.

</details>

<a id="guide-docs-panel-backup-restore-fa-md"></a>
<details>
<summary>پشتیبان‌گیری و انتقال VPN-UI</summary>

در صفحهٔ اصلی پنل، گزینهٔ دریافت بکاپ یک آرشیو نسخه‌بندی‌شده می‌سازد. دانلود دستی و ارسال زمان‌بندی‌شدهٔ ربات تلگرام از یک مسیر خروجی استفاده می‌کنند. مسیر API دریافت SQLite خام برای اسکریپت‌های قدیمی همچنان در دسترس است. فرم بازیابی فایل خام قدیمی و ZIP نسخهٔ ۱ را می‌پذیرد.

## محتوای آرشیو

- یک Snapshot سازگار SQLite شامل همهٔ جدول‌ها و رکوردهای ثبت‌شده، ارتباط کلاینت‌ها و ورودی‌ها، سهمیه و اعتبار، اطلاعات تمدید و رزرو، تنظیمات و اتصال‌های Telegram و تنظیمات پنل.
- دایرکتوری گواهی هم‌مسیر دیتابیس، شامل مخزن اصلی `cert/managed`، مخزن پروفایل‌های نام‌گذاری‌شده `cert/profiles`، نسخه‌های گواهی و لینک فعال، کلید خصوصی، زنجیرهٔ کامل، دفترچهٔ SSL Manager، ترجیح Auto Renew و وضعیت و حساب ACME.
- گواهی و کلید TLS پیکربندی‌شده برای رابط وب و Subscription، حتی اگر این جفت‌ها خارج از مخزن گواهی پنل باشند. در مقصد، نسخهٔ پشتیبان آن‌ها زیر دایرکتوری گواهی بازیابی می‌شود.
- برنامهٔ ACME و افزونه‌های DNS توسط همان باینری پنل در اولین استفاده استخراج می‌شوند. فایل‌های موقت کار، سوکت‌ها و قفل صدور همراه آرشیو نیستند.

## بازیابی روی مسیر نصب دیگر

1. همان نسخهٔ سفارشی پنل یا نسخهٔ سازگار را روی مقصد نصب کنید.
2. از گزینهٔ بازیابی در پنل استفاده کنید. برنامه مسیرهای داخل آرشیو، سلامت SQLite و جفت گواهی و کلید فعال را پیش از جایگزینی بررسی می‌کند. قبل از اعمال تغییر، آرشیو بازیابی جداگانه با دسترسی `0600` روی مقصد نگه داشته می‌شود.
3. مسیرهای مصرف‌کنندهٔ SSL Manager در تنظیمات پنل، اشتراک و تنظیمات ورودی‌ها به مسیر گواهی مقصد منتقل می‌شوند. لینک فعال نسبی است و مسیرهای نصب استاندارد ACME هم به مقصد بازنویسی می‌شوند.
4. زمان بازیابی را هماهنگ کنید. بازیابی از مسیر موجود جایگزینی دیتابیس استفاده می‌کند و برای فعال‌شدن پیکربندی بازیابی‌شده به راه‌اندازی مجدد کنترل‌شدهٔ هسته و پنل نیاز دارد. گرفتن بکاپ به Restart نیاز ندارد.
5. SSL Manager، سرویس HTTPS پنل و Subscription و تنظیمات Auto Renew را پس از بالا آمدن کنترل کنید.

DNS، اعتبارنامه‌ها و مجوزهای خارجی و امکان رسیدن CA به HTTP/DNS Challenge باید روی سرور مقصد برقرار باشند. فایل‌های دلخواه بیرون از مخزن SSL، به‌جز جفت‌های TLS رابط وب و اشتراک که صریحاً بسته‌بندی می‌شوند، و فایل‌ها و سرویس‌های خود Nodeهای راه دور در آرشیو پنل نیستند. فایل SQLite قدیمی دادهٔ خارج از دیتابیس را ندارد و نمی‌تواند گواهی غایب را بازیابی کند.

</details>

<a id="guide-docs-groups-fa-md"></a>
<details>
<summary>گروه‌های پویا و مهاجرت کاربران فعلی</summary>

**نسخهٔ پایدار v1.0.0:** گروه‌ها مرجع دسترسی قابل استفادهٔ مجدد هستند؛ مالک و مجوزهای مدیر/نماینده همچنان محدودهٔ عملیات را محدود می‌کنند. تغییر گروه نباید رمز یا شناسهٔ ساب را عوض کند. تمدید دستی هم عضویت و دسترسی را بازنشانی نمی‌کند. [راهنمای پنل](#guide-docs-panel-guide-md) و [تمدید](#guide-docs-client-renewal-md).

در اولین اجرای نسخهٔ جدید، برای هر اینباند موجود یک گروه جدا با نام اینباند و شناسهٔ آن ساخته می‌شود. هر کاربر دقیقاً عضو گروه‌های متناظر با اینباندهای فعلی خودش می‌شود. مثلاً کاربری که اینباندهای ۲ و ۵ را دارد، عضو گروه‌های همان دو اینباند می‌شود؛ کاربری که فقط اینباند ۲ را دارد، فقط عضو گروه آن خواهد بود.

مهاجرت تنظیمات اتصال را بازنویسی نمی‌کند. نام کاربر، رمز، UUID، کلیدهای مخصوص پروتکل، حجم و مصرف، تاریخ انقضا، وضعیت فعال یا غیرفعال هر اتصال و لینک اشتراک حفظ می‌شوند. فرایند یک بار و داخل تراکنش اجرا می‌شود؛ شکست فرایند، گروه یا عضویت ناقص باقی نمی‌گذارد.

پس از آپدیت:

1. مدیر دارای مجوز مشاهده و ساخت/ویرایش گروه، از منوی «گروه‌ها» گروه می‌سازد یا ویرایش می‌کند.
2. اینباند جدید ابتدا ساخته می‌شود و سپس باید به یک گروه اضافه شود. راه‌اندازی مجدد پنل برای اینباندهای جدید گروه خودکار نمی‌سازد.
3. در ساخت، ویرایش و ساخت گروهی کاربران، گروه انتخاب می‌شود؛ اینباندها از اجتماع گروه‌های انتخاب‌شده محاسبه می‌شوند.
4. مدیر اصلی در ویرایش نقش نماینده می‌تواند «گروه‌های مجاز» یا «اجازهٔ همهٔ گروه‌ها» را تنظیم کند. در فرم افزودن و ویرایش نماینده هم گروه انتخاب می‌شود و نیازی به واگذاری جداگانهٔ اینباند نیست. دسترسی اینباند نماینده از گروه‌های انتخاب‌شده محاسبه می‌شود و با تغییر گروه به‌روز می‌شود.

افزودن یا حذف اینباند در گروه، برای همهٔ کاربران آن گروه اعمال می‌شود. اگر کاربر از گروه دیگری هم به همان اینباند دسترسی داشته باشد، آن اتصال حفظ می‌شود. خالی کردن گروه، حساب و اعتبار کاربران را حذف نمی‌کند و با افزودن دوبارهٔ اینباند، اعضای قبلی دوباره سرویس می‌گیرند. اگر ظرفیت یک اینباند کافی نباشد یا ترکیب پروتکل‌ها ناسازگار باشد، کل تغییر گروه رد می‌شود و وضعیت قبلی باقی می‌ماند.

گروهی که کاربر دارد یا در نقش نماینده استفاده شده، پیش از انتقال کاربران یا تغییر نقش قابل حذف نیست. تغییر صرف نام گروه، تنظیمات کاربران را بازنویسی نمی‌کند.

باگ ذخیرهٔ نمایندهٔ منتقل‌شده از بکاپ نیز رفع شده است: تغییر مشخصات یا الزام تأیید دومرحله‌ای، دسترسی‌های قبلی را حفظ می‌کند. دسترسی افزوده‌شده با گروه‌های مجاز نقش بررسی می‌شود. خطای ذخیره داخل فرم نمایش داده می‌شود و فرم برای اصلاح باز می‌ماند.

## گروه‌های منتقل‌شده از بکاپ پاسارگاد

آپدیت، گروه‌های اصلی را از اطلاعات ذخیره‌شدهٔ بکاپ، با نام، شناسهٔ مبدأ، اینباندها و وضعیت غیرفعال بازیابی می‌کند. این گروه‌ها با برچسب PasarGuard در صفحهٔ گروه‌ها قابل مدیریت هستند. نیازی به واردکردن دوبارهٔ بکاپ نیست.

گروه‌های جداگانهٔ اینباندها و عضویت کاربران فعلی طبق مهاجرت قبلی حفظ می‌شوند. کاربران خودکار عضو گروه بزرگ‌تر پاسارگاد نمی‌شوند؛ چنین کاری ممکن است ورودی اضافه به آن‌ها بدهد. عضویت اصلی کاربران در گروه‌های بکاپ‌های قدیمی به شکل مستقل نگه‌داری نشده بود؛ از روی اینباندها هم نمی‌توان آن را با قطعیت بازسازی کرد. برای انتقال کاربران فعلی به یک گروه اصلی، در ویرایش کاربر یا عملیات گروهی گروه مقصد را انتخاب و گروه‌های جایگزین قبلی را حذف کنید.

نماینده‌های قدیمی به گروه‌هایی منتقل می‌شوند که اجتماع اینباندهایشان دقیقاً با دسترسی فعلی برابر است. گروه اصلی پاسارگاد فقط وقتی واگذار می‌شود که تمام اینباندهای آن از قبل در دسترس نماینده بوده باشند؛ برای بخش باقی‌مانده از گروه‌های تک‌اینباندی استفاده می‌شود. تغییر دستی محدودیت نقش در پنل حفظ می‌شود. پس از مهاجرت، مجوزهای قدیمی اینباند دیگر منبع دسترسی نماینده نیستند.

غیرفعال‌کردن گروه، اتصال‌های مختص آن را از اعضا و دسترسی‌های نمایندگان می‌گیرد؛ عضویت و حساب باقی می‌ماند. گروه غیرفعال برای ساخت کاربر قابل انتخاب نیست. فعال‌کردن مجدد گروه، با همان کنترل ظرفیت و سازگاری پروتکل انجام می‌شود.

## نقش‌ها و دسترسی ادمین‌ها

در نقش‌های ادمین چهار مجوز مستقل «مشاهدهٔ گروه‌ها»، «ساخت گروه»، «ویرایش گروه» و «حذف گروه» وجود دارد. مجوز مشاهده، صفحه و فهرست گروه‌ها را باز می‌کند؛ هر تغییر به مجوز همان عملیات هم نیاز دارد. این مجوزها در حالت «مجوزهای سفارشی» ادمین هم قابل تنظیم‌اند. مجوزهای مدیریت خود اینباندها همچنان جدا هستند.

در ساخت و ویرایش ادمین، گروه‌های قابل دسترسی انتخاب می‌شوند. این انتخاب محدوده را تعیین می‌کند؛ نقش یا مجوزهای سفارشی تعیین می‌کنند ادمین در آن محدوده چه کاری می‌تواند انجام دهد. تغییر ورودی‌های گروه، دسترسی ادمین‌های عضو را خودکار به‌روز می‌کند. برای مدیریت زیرساخت، گروه غیرفعال هم برای ادمین قابل دسترسی می‌ماند تا بتواند تنظیم و فعالش کند؛ مشتری جدید از گروه غیرفعال سرویس نمی‌گیرد.

آپدیت، دسترسی ادمین‌های قبلی را یک بار به گروه‌های معادل تبدیل می‌کند، بدون اینکه ورودی اضافه‌ای به آن‌ها بدهد یا عضویت و اطلاعات مشتریان را تغییر دهد. اگر گروه فعلی شامل ورودیِ خارج از دسترسی ادمین باشد، برای حفظ محدودهٔ دقیق، گروه تک‌ورودی مناسب استفاده یا ساخته می‌شود. دارندگان قبلی مجوز ویرایش اینباند که از قبل همهٔ عملیات گروه را داشتند، مجوزهای معادل گروه را می‌گیرند؛ تغییرات بعدی نقش و لغو دسترسی با ری‌استارت برنمی‌گردد.

ادمین سازنده می‌تواند ورودی جدیدِ بدون گروه را تنظیم کند و سپس خودش یا مدیر آن را به گروه مناسب اضافه کند. ورودی جدید خودکار گروه‌بندی نمی‌شود. پس از اولین تخصیص گروه، دسترسی فقط از گروه‌ها پیروی می‌کند؛ حذف آن از گروه، دسترسی قبلی سازنده را زنده نمی‌کند.

## ساخت و جایگزینی اینباند

اینباند را می‌توان پیش از ایجاد هر گروهی ساخت. فرم افزودن و کلون، فقط شنوندهٔ بدون کاربر می‌سازند؛
تغییر الگوریتم Shadowsocks هم کاربر تصادفی ایجاد نمی‌کند. بعد از حذف اینباند، پیوند گروه به آن حذف
می‌شود ولی حساب و مصرف حفظ می‌شود. اینباند جدید با همان نام و پورت را دوباره در گروه انتخاب کنید؛
شناسه و دسترسی اینباند حذف‌شده خودکار به آن منتقل نمی‌شود.

</details>

<a id="guide-security-audit-fixes-md"></a>
<details>
<summary>Security audit fixes — 2026-10-14</summary>

## Stable v1.0.0 security scope

The first stable release retains authenticated sessions bound to account security state, protected owner operations, role/assignment checks, representative two-factor enrollment, verified node TLS/leases and private backups. The pinned toolchain/dependency checks are defined by [go.mod](go.mod) and the [release workflow](.github/workflows/release.yml), including dependency scanning. Per-request HTML language isolation prevents concurrent visitors changing each other's displayed locale. Subscription tokens and exported client profiles remain secrets.

Dated audit findings below are records of the examined source and fixes, not a guarantee that a running server is uncompromised. Database/configuration comparison alone cannot inspect every live runtime or host persistence mechanism. Do not disable TLS/origin/authentication protections to diagnose access issues. For backup and operating procedures see the [panel guide](#guide-docs-panel-guide-md).

Delegated settings follow-up: the explicitly granted panel-settings permission
now opens and manages the complete settings page through roles or custom grants,
including Telegram, LDAP, certificates and the systemd service. Settings API
routes use this grant rather than an additional owner-only check. Per-account
password/2FA operations still target only the caller, and the retired global 2FA
secret is never returned. Protected owner-account edits, database access and
executable replacement retain their separate guards. API tests cover manual and
role grants, absent/revoked permissions and input validation; Chromium verifies
load/save/reload in English and Persian.

These fixes address the six confirmed findings reviewed against
`67cb5d40a85764a28fb26e3f7c227486d75e3242`. Update both the central panel and
location agents to receive the embedded Xray fix.

| Finding | Change | Compatibility checks |
| --- | --- | --- |
| A1: OpenVPN directive injection | Validate DNS as IP addresses and reject control characters in certificate paths, both on writes and configuration generation. Quote paths using OpenVPN token escaping. | IPv4/IPv6 DNS, paths containing spaces and quotes, inline certificates, optional TLS-Crypt, and both TCP/UDP exports. |
| A2: host file transfer through node snapshots | Read only active, protocol-specific certificate fields. Require regular, bounded files with valid certificate/key/static-key material. Stage bundles before publishing them. | Certificate chains, managed renewal symlinks, native OpenVPN static keys and ordinary node synchronization. |
| A3: SSH host key exposure | Redact the singular `hostKey` from representative inbound reads, including the shared WebSocket read model. | Keep the representative's own SSH credentials and retain the stored server identity. |
| A4: incomplete socket setup reported as ready | Propagate listener controller and configured socket-option failures. Preserve the existing unsupported optional TCP timeout fallback and explicit MPTCP behavior. | Actual TCP/UDP TPROXY sockets, socket marks, normal TCP and existing native VPN data-plane tests. |
| A5: overview status permission bypass | Apply Overview permission checks to server status/history endpoints and revalidate live roles before WebSocket status delivery. Remove global traffic from representative status and hide its graph. | Assigned client operations, UUID generation, own representative quota and client refreshes after Overview revocation. |
| A6: Telegram backup without owner authorization | Require the panel owner and Overview management on `POST /panel/api/backuptotgbot`; GET cannot trigger a backup. | Owner access and rejection of delegated managers and non-owner super administrators; tests never send a Telegram message. |

## Certificate path permissions

A delegated inbound administrator can keep an existing certificate binding, use
inline certificate material, or choose a certificate from SSL Manager. Only the
panel owner can introduce a new external file path through inbound creation,
editing or import. Existing certificate paths and renewal links remain in place;
this change does not move certificates or replace client keys.

## Existing SSH host keys

The redaction fix does not rotate server host keys, which would invalidate
clients' existing host-key pins. If an untrusted representative previously had
access to an SSH inbound, the owner should rotate that inbound's host key and
update affected clients' trusted fingerprints.

## Verification scope

Regression tests cover the six reported cases and corresponding allowed
behavior. The release workflow also exercises both CPU architectures, native VPN
integration, node billing and synchronization, subscriptions, browser navigation,
installation/rollback and dependency scans. These checks do not replace testing
an operator's own firewall, kernel and client networks.

## Representative Overview permission follow-up

An imported or default representative role can contain `system.read=true` while
that representative's explicit Overview switch is off. The switch now governs
navigation, direct page access, server APIs and live WebSocket status consistently.
It also governs Overview management separately. Removing access hides an already
open dashboard and navigates back through the server's current page permissions;
client operations remain available. Host status/Xray events are withheld without
the required view permission, and Overview responses use `Cache-Control: no-store`.

</details>

<a id="guide-security-md"></a>
<details>
<summary>Security and deployment</summary>

## Stable v1.0.0 security scope

The first stable release retains authenticated sessions bound to account security state, protected owner operations, role/assignment checks, representative two-factor enrollment, verified node TLS/leases and private backups. The pinned toolchain/dependency checks are defined by [go.mod](go.mod) and the [release workflow](.github/workflows/release.yml), including dependency scanning. Per-request HTML language isolation prevents concurrent visitors changing each other's displayed locale. Subscription tokens and exported client profiles remain secrets.

Dated audit findings below are records of the examined source and fixes, not a guarantee that a running server is uncompromised. Database/configuration comparison alone cannot inspect every live runtime or host persistence mechanism. Do not disable TLS/origin/authentication protections to diagnose access issues. For backup and operating procedures see the [panel guide](#guide-docs-panel-guide-md).

## Security update (2026-10-11)

This update fixes confirmed issues in the panel:

- Submitted login passwords no longer enter logs or Telegram login notifications.
- Signed login cookies are bound to current credentials and two-factor settings.
  Password changes and disabling an administrator revoke previous sessions;
  logout revokes every session for that account, including copied cookies.
  Existing WebSockets revalidate credentials before sending each update.
- Existing authenticators cannot be replaced using a new authenticator's code.
  First-time authenticator enrollment requires the current password.
- Login and credential-change requests have bounded bodies and rate limits.
  Untrusted forwarded IP headers cannot bypass the per-IP limit.
- Browser requests and WebSocket upgrades check the complete origin, including
  scheme and port. Config previews and connection logs display untrusted values
  as text rather than executable HTML.
- Database files, SQLite sidecars and newly created database backups use mode
  0600. New database directories use mode 0700.
- Known vulnerable Go dependencies were updated in both the panel and embedded
  Xray. The custom QUIC fork retains its transport features and includes the
  upstream HTTP/3 trailer decoding fix (GO-2026-5676).

Hysteria managed inbounds reject shared fallback authentication when their account
list is empty. Duplicate credentials cannot replace another account. Removed accounts
cannot open new TCP streams or continue sending UDP datagrams on an authenticated
QUIC connection; authentication state is synchronized with stream dispatch.

All users must log in again after installing this update. Update both the panel
and dedicated node agents. For each existing node, then request installation
of Xray again from the central panel's Nodes → Cores page. This refreshes the
on-disk Xray binary; updating the agent alone preserves existing installed cores.

Old logs, Telegram messages and backups are not erased by this update. If login
failures or incorrect two-factor codes were submitted on an older version,
rotate the affected panel passwords and restrict access to those old records.
Existing copies of backups may still have their old filesystem permissions.

## Browser navigation and domain checks

User-initiated top-level GET navigation to the registered panel HTML pages is allowed
through Fetch Metadata checks, including the existing-session redirect after opening
an external link. Login and role/permission guards still decide access. The exception
matches the configured base path and registered route exactly; it does not permit
cross-site API reads, POST requests, iframes, logout or WebSocket connections. Explicit
foreign Origin headers remain rejected.

Domain checks compare DNS names without case or a final root dot and normalize IP
literals; other domains and malformed authorities remain forbidden. Panel middleware
403 responses are not cached and include `X-VPN-UI-Error: origin-rejected` or
`domain-rejected` for diagnosis without exposing credentials or the private base path.

## HTTPS and reverse proxies

Use HTTPS for browser access. HTTP cannot protect passwords or cookies in transit.
Native panel TLS sets Secure login cookies automatically.

The default configuration trusts no reverse proxy headers. If HTTPS terminates
at a proxy, configure only its actual IP addresses or CIDRs using the service
variable `VPN_UI_TRUSTED_PROXIES`. For a local reverse proxy, for example:

```ini
# systemctl edit vpn-ui
[Service]
Environment="VPN_UI_TRUSTED_PROXIES=127.0.0.1,::1"
```

Then run `systemctl daemon-reload` and `systemctl restart vpn-ui`. The proxy must
preserve the public Host header and overwrite X-Forwarded-Proto and forwarded
client IP headers. Restrict direct access to the backend when using a proxy.
Do not trust 0.0.0.0/0 or ::/0.

## Administrative permissions

The historic first active administrator is recorded as the protected panel owner
on upgrade; new installs mark the initial account as owner. Ownership is independent
of the super-administrator switch. The active owner retains administrator and role
management, so it can restrict its operational permissions without losing recovery
access. Other super administrators cannot edit, disable or delete that account, or
change a role assigned to it.

Database export/restore, executable replacement, private authentication settings and
central daemon configuration writes additionally require the protected owner. These
operations could otherwise bypass account protection. Node management remains an
explicit delegated permission and applies to the remote node.

Administrator roles are live permission sets. Existing sessions use the current
role on each request; missing roles grant no operational permissions. Inbound access
is assigned per administrator. Roles never grant super-administrator status or panel
ownership. Assigned roles must be detached before deletion. The owner can repair a
missing role through administrator management.
Protect database backups: they contain credential hashes, VPN credentials and
subscription tokens. The panel's process and root account require protection.

## Verification and scope

Regression tests cover authentication, credential changes, copied-cookie
revocation, cross-origin requests, proxy spoofing, private database/backup modes,
role and ownership boundaries, and browser HTML injection. CI scans the panel
and embedded Xray with govulncheck and tests the backported QUIC trailer limit.
The final scan finds no affected symbols or imported packages. The unused
`golang.org/x/crypto/openpgp` package has an advisory without a fixed version;
neither the panel nor Xray imports it.

This review is not a guarantee that all vulnerabilities are absent. Other bundled
third-party VPN engines and live-server operating-system configuration have not had a
complete penetration test as part of this review.

Report suspected vulnerabilities privately to the repository owner before
posting credentials, tokens or exploit details publicly.

</details>

<a id="guide-account-slot-plan-md"></a>
<details>
<summary>Stable account addressing</summary>

## v1.0.0: current behavior

Account slots are persisted identities, not the current row order. Deleting another account must not renumber existing peers. User/device limits reserve address capacity; changing them can require reconciliation. Back up before importing or repairing slot assignments. A membership change is not a credential reset.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/vpnrange.go](web/service/vpnrange.go) ·
[web/service/account_slot_test.go](web/service/account_slot_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/account-slot-plan.md).

</details>

<a id="guide-accounts-upgrade-guide-md"></a>
<details>
<summary>Upgrading to the accounts model</summary>

## Stable release account rules

v1.0.0 retains existing identities and usage during upgrade. An unassigned account can be managed by the protected owner; the backfill invariant below describes migration of old served accounts, not a rule requiring every newly created account to have a membership. Groups control reusable assignments. Distinct accounts sharing a subscription ID stay separate accounts and quotas. Current-period counters, lifetime representative usage and cumulative node cursors must not be confused.

Manual **Renew** resets current usage, restarts the recorded duration and enables the account without changing credentials/access; unknown old durations prompt for days. Ordinary **Reset traffic** does not restart expiry. See [renewal](#guide-docs-client-renewal-md) and [panel operations](#guide-docs-panel-guide-md). Back up consistently before migration/repair; usage repair cannot reconstruct historical source-inbound attribution that was never recorded.

> This guide describes the account layer, not importing a PasarGuard ZIP. For ZIP conversion use
> [the migration guide](#guide-migration-install-migration-fa-md). Representative ownership follows the
> [current role/account model](#guide-reseller-plan-md).

What happens to a live panel when this version starts, what it does to your data, and how to get
back if you want to.

Written for the case that matters: a panel with hundreds of sold accounts, being upgraded by an
operator who cannot afford to move a single address or invalidate a single installed client config.

---

## 0. The short version

The accounts backfill is designed to preserve existing client data while adding account/membership
records. Preparatory subscription-ID and slot migrations may also populate missing metadata. Back up
the stopped database before upgrading and verify actual subscriptions and VPN connectivity
afterwards.

The new capability is opt-in per account: until you tick a second inbound on somebody, every account
behaves exactly as it did before.

---

## 1. What actually runs on first start

In order, on every start (not only the first):

1. `MigrationSubIds` and `MigrationAccountSlots`, which already ran in previous versions.
2. **A tagged database backup**, once, to `<db dir>/backups/vpn-ui_pre-accounts_<timestamp>.db`
   (with its `-wal`/`-shm` sidecars). The WAL is checkpointed first so the copy is as close to a
   point-in-time snapshot as a file copy gets. **If this fails, the migration does not run at all.**
   The panel starts normally on the legacy model and logs an error. An upgrade without a good backup
   is not worth it.
3. **`MigrationAccounts`**, the backfill.

### The one property everything rests on

> `MigrationAccounts` is **additive only**. It inserts into `accounts` and `account_inbounds`. It
> never writes to `inbounds`, `client_traffics`, `reseller_clients` or `inbound_client_ips`.

That single constraint is what makes the upgrade safe, and it buys four things for free:

- A failed backfill rolls back its transaction; protected client data stays unchanged. Schema
  creation and other migrations can still change database bytes.
- There is no half-migrated state you could be left serving from. `settings.clients` stays the truth
  the whole time, and every daemon, config generator and address allocator keeps reading it
  unchanged.
- An **older binary put back afterwards ignores both new tables** and behaves exactly as it did
  before.
- The pass can be aborted, retried or skipped with no consequence.

There is a test that snapshots all four of those tables before and after the pass and fails loudly
if a single byte moved (`TestMigrationAccountsIsAdditiveOnly`).

### The verification gate

Before the transaction commits, three invariants are checked:

1. Every client entry with an email has exactly one account and exactly one membership on that
   inbound.
2. Every account has at least one membership.
3. **The projection round-trips.** Re-rendering each account back into a client entry reproduces the
   entry that is stored.

If any check fails the **whole pass rolls back**, the migrated flag stays unset, and the panel runs
on the legacy model exactly as before. Half-enabling is not an option.

Check 3 compares _effective meaning_, not stored bytes, and the difference is deliberate. An absent
JSON key equals its zero value (`model.Client` declares `totalGB`, `subId`, `comment` and friends
without `omitempty`, so entries written by older binaries are simply missing keys the projection now
writes as zeros); `email` folds through the same lower-and-trim rule identity is compared by
everywhere else; and a missing `slot` falls back to the list index, which is the address the account
is on right now. A byte-identity gate would have rolled the migration back on essentially every
upgraded panel.

---

## 2. Cases it handles, and how

| Case                                         | What happens                                                                                                                                                                                  |
| -------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Client with no email                         | Skipped and counted. No email, no account identity.                                                                                                                                           |
| `"bob "` and `"bob"`                         | Folded into ONE account. They were always the same person.                                                                                                                                    |
| Same email on two inbounds, same values      | One account, two memberships. This is the feature.                                                                                                                                            |
| Same email on two inbounds, DIFFERENT quotas | First inbound (lowest id) wins, both memberships created, the divergence is **recorded in the report**. Reachable only through a DB import or a hand-edited DB; the service layer refuses it. |
| Copied accounts `bob` and `bob_5`            | Stay **two separate accounts**. They have separate emails and separate quotas, which is what they are. No merge is guessed from the suffix.                                                   |
| Unparseable settings JSON on one inbound     | That inbound is skipped and listed in the report. It stays on the legacy path and keeps working. The rest migrate.                                                                            |
| Client with no `slot`                        | Stamped with its list index, which is the address it is already on.                                                                                                                           |
| wg-c / awg per-device keypairs               | Preserved verbatim. See section 5.                                                                                                                                                            |
| Orphaned `client_traffics` rows              | Left alone.                                                                                                                                                                                   |

The report (accounts created, memberships created, inbounds skipped, clients skipped, conflicts) is
stored in the settings table under `accountsMigrationReport`.

---

## 3. Using the feature

An account is put on several inbounds by sending a repeated `inboundIds` field to the existing
routes:

```
POST /panel/api/inbounds/addClient
POST /panel/api/inbounds/updateClient/:clientId
```

Bodies are **form-urlencoded**, not JSON (the panel posts everything through `Qs.stringify`, and Gin
binds with `ShouldBind`).

```
id=3&inboundIds=3&inboundIds=7&inboundIds=9&settings={"clients":[{...}]}
```

Semantics, and the distinction matters:

- **`inboundIds` absent** means "just the inbound in the body". This is what every existing caller
  sends, so the Telegram bot, the bulk paths and any script you already wrote keep behaving exactly
  as before.
- **`inboundIds` present** means "these inbounds and no others". Unticking one **removes** the
  account from it.

### What it refuses, and why

**Two inbounds of the same protocol, for l2tp, pptp and ikev2.** Those three authenticate through a
shared daemon that sends a bare NAS-Identifier (`l2tp`, not `l2tp-3`), so the RADIUS server cannot
tell which inbound a login belongs to and resolves it to whichever has the lower id. The account
would be created, appear on both, log in fine, and always be served by one of them, silently taking
that inbound's address range and user limit.

`openvpn`, `openconnect` and `sstp` already send `<proto>-<inboundId>` and resolve exactly, so two
memberships on those are allowed.

### Ownership

Every id in `inboundIds` is checked against the caller's grants, not just the target. Adding and
removing are authorized separately: you may only remove an account from an inbound you own, so
editing a shared account without ticking an inbound you cannot see leaves it alone rather than
unprovisioning it.

---

## 4. What this fixes on the way

These were live bugs before the accounts layer and are fixed by it. If you have ever used **Copy
Clients**, you have been exposed to them.

- **Quota depletion was inbound-scoped.** One traffic row names one inbound, so when an account ran
  out of traffic it was removed from that inbound only and **kept passing traffic on every other
  one**, while still billing into the same row. `up + down` grew past `total` forever with `enable`
  already false. Free traffic, silently. (Three separate code paths had this: the disable sweep, the
  generated Xray config, and the live no-restart push.)
- **Delayed start and auto-renew converted on one inbound only**, so the others kept a negative
  expiry forever and rendered as "delayed start" on an account whose clock had been running since
  its first connection.
- **An account on vless AND l2tp lost its vless routing rule.** The moment an email had any tunnel
  address it was moved out of the rule's `user` list and replaced by a source-IP match, which covers
  tunnel addresses only.
- **Admin visibility was decided by whichever inbound the traffic row named.** An admin holding
  inbound B but not A was denied every per-client route for a client sitting in their own inbound.
- **No validation existed on emails, subIds or VPN usernames.** The credential VPNs authenticate out
  of whitespace-delimited, line-oriented files (so a newline in a username appends a record the
  operator never created), the openvpn per-client block is a file _named_ after the username (so a
  `/` or `..` escapes the directory), the subId is used directly as the `/sub/<subId>` path
  component, and Xray's counter is named `user>>><email>>>>traffic` (so a `>` misattributes traffic
  between accounts). None of it was rejected anywhere.

  Now enforced on all four write paths: `AddInbound`, `UpdateInbound`, `AddInboundClient` and
  `UpdateInboundClient`. Each is separately reachable from the API, so any one left out would be a
  hole the whole class walks through.

  **The upgrade itself cannot strand anyone, and neither can a legacy account.** Only entries that
  actually CHANGED are held to the rules. The whole-inbound save posts every client on the inbound,
  so without that exemption a single account created years ago with a space in its username would
  fail validation on every later save, and the operator could not change the inbound's DNS, rename
  it, or add an unrelated account until they first fixed that one row. On a panel with hundreds of
  sold accounts that would be an upgrade that bricks an inbound.

  So: a pre-existing bad value keeps working, stays deletable, and can still have its quota or
  expiry edited. What it cannot do is be edited into a _different_ bad value, because the exemption
  is on the exact (email, subId, username) triple: touch any part of it and the whole triple is new
  and is held to the current rules. Creating a bad value is refused outright.

---

## 5. Why the projection cannot lose your data

`settings.clients` remains the only thing every daemon, allocator and config generator reads.
Accounts are rendered back _into_ it. Two rules make that safe:

1. **Overlay, never rebuild.** Rendering starts from the entry that is already there and writes only
   the fields the account owns. This is load-bearing: `model.Client` does not model wg-c/awg
   `devices[]` at all, so a rebuild-from-known-fields would have destroyed **every per-device
   WireGuard keypair on first write**, invalidating configs already installed on your users'
   devices. The membership row also keeps the original entry verbatim.
2. **Splice in place, never reorder.** Position is load-bearing: an account with no explicit slot
   falls back to its index in `clients[]`, so compacting the array would move live sessions onto
   other accounts' tunnel addresses. Every pool-protocol entry is written with an explicit slot so
   this cannot happen.

---

## 6. Getting back out

Three levels, in increasing order of bluntness.

### 6.1 Binary rollback

The two tables are additive, so an older binary ignores them and reads `settings.clients` unchanged.
Clean right up until you create your first multi-inbound account; lossy after that, because the
non-home inbounds lose quota enforcement again.

### 6.2 `/opt/vpn-ui/vpn-ui-amd64 revert-accounts`

Drops the accounts layer and clears the migrated flag.

On a panel where every account is on ONE inbound this is **exactly a no-op for the data plane**:
every account keeps its entry, credentials and address, and only the two index tables go.

It **refuses** while any account is on several inbounds, and names them. That refusal is the point,
not an inconvenience: dropping the tables there would leave several settings entries sharing one
email and one `client_traffics` row, which is the shape that leaks quota between inbounds. Put those
accounts back on a single inbound first (edit the client, untick the extras), then re-run it.

### 6.3 The pre-accounts backup

`<db dir>/backups/vpn-ui_pre-accounts_<timestamp>.db`, taken before the first pass. Stop the panel,
put the file back, start it.

---

## 7. Known limits

- **Two inbounds of the same protocol** are refused for l2tp, pptp and ikev2 (see section 3).
  Lifting it needs per-inbound NAS-Identifiers in those three shared daemon configs.
- **Traffic multipliers cannot be attributed for the Xray-native protocols.** The core's own counter
  is named `user>>><email>>>>traffic>>>uplink` with no inbound component, so an account on vless
  _and_ trojan gets one number covering both and there is nothing to attribute it by. Those bytes
  bill at the **highest** multiplier among the account's inbounds, so the ambiguity can only
  over-bill, never hand out free traffic. The tunnel protocols and the two relays are billed at
  their real source.
- **Address pool consumption multiplies.** One account on l2tp + pptp + openvpn + openconnect at K=1
  consumes 4 slots and 5 addresses (openvpn contributes two, its UDP address and its TCP mirror). At
  K=16 it consumes 4 slots and 80. The pool capacity guard will fire sooner than it used to.
- **Per-membership quotas do not exist.** The whole point is one quota per account. A per-inbound
  sub-cap would be a new column on the membership row.

</details>

<a id="guide-amneziawg-plan-md"></a>
<details>
<summary>AmneziaWG</summary>

## v1.0.0: current behavior

Install the core and matching kernel/module prerequisites before enabling an inbound. Obfuscation parameters belong to the server and must match exported profiles. Device slots have separate keys and tunnel IPs; reuse of one profile shares its peer. Node and central forms use the same account model. Reinstallation must preserve device credentials and address slots.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/awg.go](web/service/awg.go) ·
[awgsrc/awgsrc.go](awgsrc/awgsrc.go) · [web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/amneziawg-plan.md).

</details>

<a id="guide-build-acme-readme-md"></a>
<details>
<summary>Bundled acme.sh</summary>

**v1.0.0 packaging:** the full central and node release binaries embed the pinned ACME client. Installing the client offline does not make certificate issuance offline: challenge validation and renewal need the relevant network/DNS access. Keep account keys and certificates private. See [offline installation](#guide-docs-offline-install-md) and [panel operation](#guide-docs-panel-guide-md).

`acme.sh` here is the vendored Let's Encrypt / ACME client, embedded into the panel binary via
`//go:embed build/acme/acme.sh` (see main.go) and written out by `vpn-ui install-acme <path>`.

## Why it is bundled

`obtain_letsencrypt_cert` in `vpn-ui.sh` used to acquire the client at runtime with
`curl https://get.acme.sh | sh`. On a box with no outbound access (or blocked DNS / firewalled
egress to get.acme.sh) that fetch fails, and the deploy printed:

    warning: acme.sh not found after install, skipping real SSL.

silently dropping to plain HTTP. Bundling makes client installation work offline; certificate
issuance and renewal still require access to the ACME service: the menu extracts this copy and runs
its `--install` locally (no network), and only the final `--issue` reaches out to Let's Encrypt
(which needs egress regardless).

## Pinned version

- Upstream: https://github.com/acmesh-official/acme.sh
- Tag: `3.1.4`
- sha256: `fcabf274d4f96966ec933879ae0257266e8ef2f7d16161f14b84dd896c0cac32`

## `dnsapi/dns_cf.sh`

The Cloudflare DNS-01 hook, from the same tag, bundled for the same reason as the client itself and
written out beside `acme.sh` by `vpn-ui install-acme <path>`.

- sha256: `9628ee8238cb3f9cfa1b1a985c0e9593436a3e4f8a9d65a6f775b981be9e76c8`

`acme.sh --install` copies a `dnsapi/` directory sitting next to it into `$HOME/.acme.sh/dnsapi/`,
which is where `_findHook` looks at issue time. Without the file on disk 3.1.4 does not fetch it:
`--dns dns_cf` fails with "Cannot find DNS API hook", and the operator is told to add the TXT record
by hand. That is why the DNS-01 path (Cloudflare token, and every wildcard certificate) needs it
vendored.

No other plugin is bundled: HTTP-01 standalone and DNS-01 via Cloudflare are the only two challenges
the menu offers, and neither `deploy/` nor `notify/` is used.

## Updating

Fetch the new tag's raw files, drop them in place, and refresh the tag + sha256s above:

    curl -fsSL https://raw.githubusercontent.com/acmesh-official/acme.sh/<tag>/acme.sh \
        -o build/acme/acme.sh
    curl -fsSL https://raw.githubusercontent.com/acmesh-official/acme.sh/<tag>/dnsapi/dns_cf.sh \
        -o build/acme/dnsapi/dns_cf.sh
    sha256sum build/acme/acme.sh build/acme/dnsapi/dns_cf.sh

</details>

<a id="guide-control-plane-framework-md"></a>
<details>
<summary>Current control plane</summary>

## v1.0.0: current behavior

The proposed web/service/cplane package is absent. Current reconciliation uses the existing services, jobs and rbridge adapters. This research is not an installation step or an unfulfilled requirement for the stable release. Central accounts, groups and node snapshots are authoritative; nodes report cumulative counters and reconcile the affected runtime.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go) ·
[web/job/xray_traffic_job.go](web/job/xray_traffic_job.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/control-plane-framework.md).

</details>

<a id="guide-device-limit-plan-md"></a>
<details>
<summary>Device and session limits</summary>

## v1.0.0: current behavior

The meaning of UserLimit depends on the protocol: address slots, VPN sessions or visible source IPs. WireGuard/AmneziaWG provide distinct device profiles. Source-IP limiting cannot distinguish physical devices behind one NAT. Zero may reserve finite address slots for some kernel VPNs, so read the protocol form rather than assuming zero always means unlimited. Node session limits are local.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/iplimit.go`
· [web/service/awg_devices_test.go](web/service/awg_devices_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/device-limit-plan.md).

</details>

<a id="guide-docs-architecture-md"></a>
<details>
<summary>Protocol architecture</summary>

## Stable v1.0.0 control and presentation layers

Central accounts own credentials, quota, expiry and subscription identity. Memberships and groups determine inbound access; role/owner policy bounds every operation. Jobs project changes into native and daemon-backed data paths. Dedicated location agents receive authenticated snapshots and return cumulative, sequenced counters. Nodes poll every second; host diagnostics normally refresh every five seconds. A lost 90-second management lease stops their data plane. See [node architecture and limits](#guide-docs-nodes-md).

HTML templates use thirteen bounded language-specific renderers. Middleware resolves cookie/header dialects per request; panel and subscription renders no longer depend on a concurrently mutable global language. The built-in management Telegram bot uses its configured language. The separate sales bot currently uses Persian; see [sales bot](#guide-telegram-bot-readme-sales-bot-md). Shared component/calendar assets are local. See [translation checks](#guide-docs-translations-md).

The diagrams below explain implementations, not certification of every protocol/kernel/distribution combination. The cplane proposal remains historical research. For current UI operations use the [panel guide](#guide-docs-panel-guide-md).

These diagrams explain representative data/control paths, not a complete protocol inventory or
live-connectivity certification. GRE also uses a managed interface and nftables; see
[its service](web/service/gre.go). Host prerequisites are listed in
[the offline guide](#guide-docs-offline-install-md).

## How the New Protocols Interact with Xray-core

```mermaid
flowchart TB
  Client["VPN Client<br/>(L2TP/IPsec · PPTP · OpenVPN · OpenConnect · SSTP · IKEv2 · WireGuard (C) · AmneziaWG)"]
  TGC["Telegram Client<br/>(MTProto Proxy)"]
  SSHC["SSH Client<br/>(ssh -D dynamic SOCKS · badvpn-udpgw for UDP)"]
  GREC["Customer Router<br/>(GRE · IP protocol 47 · optional IPsec / FOU)"]

  subgraph PANEL["vpn-ui panel — root process"]
    PROC["procmgr<br/>supervises the daemons"]
    RAD["in-binary RADIUS<br/>127.0.0.1:1812 auth · :1813 acct"]
    HOOK["OpenVPN hooks<br/>auth / connect / disconnect / evict"]
    CONF["writes Xray config:<br/>dokodemo-door inbound +<br/>per-account source-IP routing"]
    STAT["reads Xray stats (gRPC)<br/>enforces traffic / device limits"]
    SSHSRV["in-binary SSH gateway (x/crypto/ssh)<br/>no daemon, no bundle: direct-tcpip + udpgw"]
  end

  subgraph DAEMON["Bundled VPN daemons (panel children)"]
    D["xl2tpd + strongSwan/charon · pptpd · openvpn · ocserv · accel-ppp<br/>(pppd for L2TP/PPTP · accel-ppp for SSTP · charon for IKEv2 and GRE-over-IPsec)"]
    MT["telemt (MTProto Proxy)<br/>userspace relay: no tunnel, no pool IP"]
  end

  subgraph KERNEL["Linux kernel data plane"]
    IFACE["ppp0 / tun0 / wgc0 / awg0 / gre-*<br/>client is assigned a pool IP"]
    NFT["nftables mark:<br/>UDP → TPROXY · TCP → REDIRECT"]
    RULE["ip rule fwmark 1 → table 100"]
  end

  subgraph XRAY["Xray-core (bundled, panel-managed)"]
    DOKO["dokodemo-door inbound<br/>sockopt tproxy, mark 255"]
    SOCKS["socks inbound (loopback)<br/>tag = MTProto / SSH inbound<br/>username = account"]
    ROUTE{"routing:<br/>match source IP → account<br/>or socks username → account"}
    OUT["outbound<br/>freedom / proxy / WARP"]
  end

  NET["Internet"]

  %% control plane
  Client -->|"tunnel + credentials"| D
  Client -.->|"WireGuard (C): in-kernel wgc, no daemon"| IFACE
  Client -.->|"AmneziaWG: in-kernel awg (DKMS module), no daemon<br/>obfuscated handshake: Jc/Jmin/Jmax · S1/S2 · H1-H4"| IFACE
  GREC -.->|"GRE: in-kernel tunnel, no daemon and no credentials<br/>peer pinned by its public IP, or learned from its first packets<br/>optional ESP transport on the shared charon · FOU for peers behind NAT"| IFACE
  TGC -->|"obfuscated2 / dd / FakeTLS secret"| MT
  SSHC -->|"username + password (checked in-process, no RADIUS)"| SSHSRV
  D -.->|"MS-CHAPv2 Access-Request"| RAD
  RAD -.->|"Accept + pool IP"| D
  D -.->|"user-pass / client-connect"| HOOK
  HOOK -.->|"lease per-account IP"| D
  PROC --- D
  CONF --> DOKO
  CONF --> ROUTE

  %% data plane
  D -->|"decapsulated packets"| IFACE
  IFACE --> NFT --> RULE --> DOKO
  DOKO --> ROUTE --> OUT --> NET
  MT -->|"relayed TCP, socks user = account"| SOCKS
  SSHSRV -->|"direct-tcpip → socks CONNECT · udpgw → socks UDP ASSOCIATE<br/>socks user = account"| SOCKS
  SOCKS --> ROUTE

  %% accounting + return
  OUT -.->|"per-account counters"| STAT
  MT -.->|"per-account octets (Prometheus scrape)"| STAT
  SSHSRV -.->|"per-account octets (in-process counters)"| STAT
  STAT -.->|"disconnect over-limit"| RAD
  NET -.->|"replies (symmetric path back)"| OUT
```

## How RBridge Handles Non-RADIUS Protocols

WireGuard (C), AmneziaWG and the IKEv2 **PSK** / **EAP-TLS** modes authenticate with a public key or
a certificate, so they never make a RADIUS round-trip. On their own they would get no session
record, no traffic accounting, and no **User Limit** enforcement. **RBridge** (Radius Bridge) closes
that gap: once per traffic tick its **Sweeper** polls each protocol's live tunnels, enforces quota,
disable, and the per-account **User Limit** K (evicting the losers), then reconciles the survivors
into the very same in-binary **RADIUS** session registry and **nftables** accounting the RADIUS
protocols already use. A key-based protocol therefore behaves identically for usage, quota, and
device limits, and egresses through the same Xray **dokodemo-door** data plane.

For the two key-based tunnel protocols, **WireGuard (C)** and **AmneziaWG**, a **User Limit** of K
provisions K device slots per account: K keypairs, K configs and K distinct tunnel IPs, one config
per device. That is the same model the commercial providers use, and it is what makes a single
account usable on a phone, a laptop and a router at once without the devices fighting over one key.

```mermaid
flowchart TB
  subgraph SRC["Non-RADIUS protocols (public-key / certificate auth, no RADIUS round-trip)"]
    WG["WireGuard (C)<br/>in-kernel, wgctrl-managed"]
    AWG["AmneziaWG<br/>in-kernel amneziawg (DKMS), obfuscated"]
    IKE["IKEv2 PSK / EAP-TLS<br/>strongSwan charon"]
  end

  subgraph BRIDGE["RBridge, the Radius Bridge (one pass per traffic tick)"]
    SWEEP["Sweeper.Tick()"]
    P1["1 · Poll live tunnels via each Adapter"]
    P2["2 · Enforce quota + disable<br/>+ User-Limit K + strategy"]
    P3["3 · Reconcile survivors into the Sink"]
  end

  subgraph SINK["Sink, the existing RADIUS session model"]
    REG["in-binary RADIUS<br/>session registry"]
    ACCT["nftables per-account counters<br/>→ client_traffics (usage / quota)"]
  end

  XRAY["Xray-core<br/>source-IP routing → outbound → Internet"]

  %% control plane
  WG -.->|"peers + last-handshake"| P1
  AWG -.->|"peers + last-handshake"| P1
  IKE -.->|"active SAs + Framed-IP"| P1
  SWEEP --> P1 --> P2 --> P3
  P2 -.->|"evict: remove peer / terminate SA"| WG
  P2 -.->|"evict: remove peer"| AWG
  P2 -.->|"evict: terminate SA"| IKE
  P3 -->|"tunnel IP → account"| REG
  P3 -->|"add / remove counters"| ACCT
  ACCT -.->|"disabled / over-quota"| P2

  %% data plane
  WG ==> XRAY
  AWG ==> XRAY
  IKE ==> XRAY
  ACCT -.- XRAY
```

## Dedicated nodes

`cmd/vpn-ui-node` reuses the data-plane runtime without panel/admin HTTP listeners.
`nodewire` is the versioned enrollment/snapshot/report protocol; `nodeagent` persists
report delivery and polls central HTTPS. `web/service/node.go` scopes assignments
and commits cumulative high-water marks with shared billing in one transaction.
`web/service/node_worker.go` projects snapshots without resetting local meters.
An inbound `node_id` of zero denotes the central server; runtime queries exclude
remote inbounds. See [node operation and accounting limits](#guide-docs-nodes-md).

</details>

<a id="guide-docs-bot-location-migration-fa-md"></a>
<details>
<summary>انتقال سرویس بین پنل‌ها</summary>

هر پنل مبدأ و مقصد باید به ربات متصل و پنل مقصد به نسخه‌ای مجهز به API انتقال مصرف به‌روزرسانی شده باشد. مسیر انتقال مصرف فقط در اختیار ادمین اصلی پنل مقصد است. برای هر مقصد، یک دسته‌بندی متصل به گروه همان پنل تنظیم کنید. آدرس HTTP قابل استفاده است، اما نام کاربری، رمز و اطلاعات آن رمزگذاری نمی‌شوند؛ HTTPS توصیه می‌شود.

ادمین اصلی ربات در «پنل‌های متصل» می‌تواند یک، چند یا همهٔ سرویس‌های پنل مبدأ را انتخاب، دسته‌بندی مقصد را تعیین و انتقال را تأیید کند. کاربر می‌تواند فقط در صورت فعال‌بودن «تغییر لوکیشن توسط مشتری» در تنظیمات ربات، سرویس خودش را از «سرویس‌های من» منتقل کند. گروه مقصد می‌تواند چند ورودی داشته باشد. لینک جدید در سرویس‌های من ظاهر می‌شود.

ربات سهمیهٔ اصلی، مصرف ثبت‌شده، زمان پایان و مدت تمدید را به مقصد منتقل می‌کند و بعد از تأیید حساب مقصد، سرویس مبدأ را حذف می‌کند. مصرفی که هنوز در پنل مبدأ ثبت نشده ممکن است منتقل نشود؛ برای این اختلاف سقف بایتی تضمین نمی‌شود. مصرف منتقل‌شده به یک ورودی مشخص مقصد نسبت داده نمی‌شود. حساب‌هایی که نامشان در مقصد قبلاً وجود دارد و سفارش‌هایی که در حال بررسی یا تمدید هستند خودکار منتقل نمی‌شوند.

در تمدید از طریق ربات، همهٔ بسته‌های دسته‌بندی مربوط به سرویس ارائه می‌شوند و حجم و مدت بستهٔ انتخابی به سهمیه و زمان باقی‌مانده افزوده می‌شوند. اگر زمان پایان گذشته باشد، روزهای جدید از زمان تمدید محاسبه می‌شوند؛ مصرف قبلی صفر نمی‌شود. حجم یا زمان نامحدود نامحدود باقی می‌ماند. برای سرویس قدیمی که چند دسته‌بندی با گروه آن مطابقت دارند و دستهٔ اصلی ثبت نشده، مشتری دسته‌بندی را انتخاب می‌کند. ربات برای این کار از ویرایش کلاینت موجود استفاده می‌کند و نتیجه را در پنل بررسی می‌کند؛ نتیجهٔ نامشخص به بررسی ادمین نیاز دارد.

اگر شناسهٔ ویرایش کلاینت شامل کاراکترهایی مانند `/` باشد و ورودی دیگری با شناسهٔ قابل استفاده نداشته باشد، پنل باید نسخهٔ پشتیبان ویرایش با ایمیل را داشته باشد. تمدید با حساب نماینده نیز برای جلوگیری از تغییر ناخواستهٔ روزهای بسته توسط سیاست «روز به‌ازای گیگ» به نسخهٔ دارای کنترل تاریخ نیاز دارد. ربات پیش از ویرایش این قابلیت را بررسی می‌کند؛ سیاست‌های اعتبار و محدودیت‌های نماینده همچنان اعمال می‌شوند. در صورت ناسازگاری سیاست نماینده با مدت بسته، تمدید رد می‌شود و نیاز به اصلاح تنظیمات دارد.

انتقال گروهی به‌صورت صف پایدار اجرا می‌شود. اگر نتیجهٔ یک درخواست نامشخص شود، سرویس برای بررسی متوقف می‌شود و خودکار تکرار نخواهد شد؛ نتیجهٔ هر سرویس در وضعیت انتقال مشخص است. پیش از برداشتن قفل یک سرویس نیازمند بررسی، حساب‌ها و مصرف دو پنل و لینک ثبت‌شده در ربات را دستی بررسی و اصلاح کنید. انتقالی که نتیجهٔ آن مشخص نیست ممکن است بخشی از مبدأ یا مقصد را تغییر داده باشد.

ربات سروری نسخهٔ جدید را با اسکریپت مدیریت جدید به‌روزرسانی کنید. بعد از به‌روزرسانی، گزینهٔ ۹ منوی `vpn-ui-bot` برای نسخه‌های بعدی در دسترس است. پنل‌ها را نیز با نسخهٔ دارای API انتقال به‌روزرسانی کنید. پس از نصب، انتقال را ابتدا روی یک سرویس کم‌اهمیت امتحان کنید.

</details>

<a id="guide-docs-release-notes-v1-0-0-md"></a>
<details>
<summary>VPN-UI v1.0.0 — First stable release / اولین نسخهٔ پایدار</summary>

**v1.0.0 is the first stable release of the admin6501/vpn-ui fork**, based on Sir-MmD/vpn-ui
and 3X-UI. This release brings the central panel, dedicated location agent, installers and
migration tools together with a complete, current documentation set. This page describes the
stable release as a whole; older version numbers and dated live-test reports in retained design
records describe upstream development, not previous stable releases of this fork.

## اصلاحات پنل و صفحهٔ اشتراک / Panel and subscription fixes

### فارسی

- نوشته‌های منوی «فعالیت‌ها» و کارت‌های ساب در تم تیره خواناتر شدند. عنوان «مشخصات اتصال پروتکل‌های VPN» در نسخهٔ فارسی با ترتیب درست راست‌به‌چپ نمایش داده می‌شود.
- سرعت دانلود و آپلود در فهرست کلاینت‌ها همیشه زیر وضعیت آنلاین قرار می‌گیرد و با بزرگ‌نمایی روی وضعیت نمی‌افتد.
- لاگ تغییرات کلاینت، حجم قبل و بعد، اختلاف حجم، انقضای قبلی و جدید، مدت تمدید و صفر شدن مصرف را ثبت می‌کند. ثبت این جزئیات از زمان نصب شروع می‌شود.
- کارت‌های L2TP، PPTP، IKEv2، OpenVPN، OpenConnect و SSTP نام کاربری اتصال را نشان می‌دهند و در صورت تنظیم External Proxy، از آدرس و پورت آن استفاده می‌کنند.

### English

- Improved dark-theme text contrast for the Activity menu and subscription cards, and isolated the Persian native VPN heading so it reads right-to-left.
- Stacked download and upload rates below client status to prevent overlap at narrow widths and higher zoom.
- Added before-and-after quota and expiry, renewal duration, and usage-reset details to newly recorded client activity.
- Fixed the VPN login name and advertised external proxy endpoints shown on L2TP, PPTP, IKEv2, OpenVPN, OpenConnect, and SSTP subscription cards.

## فعالیت‌های پنل و صفحهٔ اشتراک / Panel activity and subscriptions

### فارسی

- **ظاهر پنل** — آیکن‌های Info در فهرست کلاینت‌ها وسط‌چین شدند و جدول اوت‌باند روی موبایل اسکرول افقی دارد تا دکمهٔ تست پینگ در دسترس باشد.
- **ورود و خروج** — مدیران و نمایندگان تاریخچهٔ حساب خودشان را با نام کاربری، IP و سیستم‌عامل می‌بینند. مالک پنل به تاریخچهٔ همه دسترسی دارد و می‌تواند لاگ قدیمی را حذف کند. ۶۰ رویداد آخر و همهٔ رویدادهای ۲۴ ساعت گذشته از حذف محافظت می‌شوند.
- **انقضای کلاینت‌ها** — اتمام حجم یا زمان به مالک ثبت‌شدهٔ کلاینت اعلام می‌شود. اعلان، تعداد موارد دیده‌نشده و پیش‌نمایش نام‌ها را نشان می‌دهد و قابل بستن است. صفحهٔ جداگانهٔ انقضا همهٔ موارد منقضی همان حساب را برای ویرایش و تمدید نشان می‌دهد.
- **تمدید خودکار** — اعلان و تاریخچهٔ جداگانه برای مالک کلاینت و مالک پنل اضافه شد.
- **تاریخچهٔ تغییرات کلاینت** — مالک پنل می‌تواند ثبت تغییرات را روشن یا خاموش کند، تاریخچه را بر اساس ماه و مالک کلاینت ببیند و لاگ ماه انتخابی را حذف کند.
- **اشتراک‌ها** — زبان پیش‌فرض فارسی است و امکان انتخاب هر ۱۳ زبان وجود دارد. نام کانفیگ از اینباند می‌آید. اطلاعات اتصال و فایل‌های VPNهای بومی در کارت‌های جدا نمایش داده می‌شوند و لینک‌های ساختگی Trojan وارد فهرست v2ray نمی‌شوند. مالک پنل می‌تواند لینک دانلود برنامه‌های Android و iOS را از منوی فعالیت‌ها مدیریت کند.

ثبت لاگ‌های جدید از زمان نصب این به‌روزرسانی شروع می‌شود.

### English

- Centered the client and protocol Info icons and made the mobile outbound table scroll horizontally to reach its ping controls.
- Added separate pages for sign-in and sign-out history, expired clients, client changes, and automatic renewals. Account visibility follows recorded ownership, with owner-wide access to sign-in and sign-out logs, client changes, and renewal history. Sign-in and sign-out log cleanup preserves both the latest 60 entries and all entries from the past 24 hours.
- Added dismissible, per-owner expiry notices and separate automatic renewal notices for the client owner and panel owner. Client change logging can be configured and cleared by month.
- Made Persian the default subscription language, retained all 13 language choices, and used inbound names as configuration names. Native VPN credentials and profiles have separate browser cards. The panel owner can manage download links for Android and iOS apps.

## Sales bot updates / به‌روزرسانی ربات فروش

The optional server bot supports multiple panels and category-bound plans, customer-selected names, wallet and card checkout, coupon limits, customer/admin messaging, subscription alerts, optional expired-service deletion, and backup/restore with scheduled Telegram backups. Transfer of bot-managed services requires a super-admin destination for importing recorded usage; unrecorded source usage can be missed. Additive renewal edits the existing client and preserves consumption, unlike the panel reset-style renewal. The bot UI is Persian; the panel's built-in Telegram management bot has separate language settings. [Bot guide](#guide-telegram-bot-readme-sales-bot-md), [راهنمای فارسی](#guide-telegram-bot-readme-sales-bot-md), [migration](#guide-docs-bot-location-migration-fa-md), [API for panel owners and representatives](api-reference.md#representative-and-bot-integration).

## تغییر جدید: حذف کاربر چندورودی

با حذف کاربر از یکی از چند ورودی، مصرف و IPهای مشترک تا حذف آخرین ورودی حفظ می‌شوند و بازپرداخت اعتبار نماینده بر اساس مصرف ثبت‌شده محاسبه می‌شود. تنظیمات سرویس پروتکل مربوط هم بازسازی می‌شود. ربات می‌تواند قابلیت پنل را تشخیص دهد، اما باید هر ورودی را جداگانه حذف و نتیجه را بررسی کند؛ در صورت قطع یا خطا، حذف ممکن است ناقص بماند و باید بررسی شود.

## Panel, protocols and presentation

- Xray outbound traffic stays within its column: upload/download use separate lines, column
  widths are balanced, and narrow tables scroll without widening the page. Successful tests
  remain successful when optional exit-IP metadata is unavailable.

- Manage Xray-native VLESS, VMess, Trojan, Shadowsocks, Hysteria2, AnyTLS, TUIC, NaiveProxy and
  native WireGuard, plus OpenVPN, OpenConnect, L2TP, PPTP, SSTP, IKEv2, kernel WireGuard,
  AmneziaWG, GRE, MTProto and the embedded SSH proxy.
- Full binaries carry the patched Xray core, portable backends, ACME client and all six base,
  Iran and Russia geoip/geosite files. OS packages and kernel/DKMS prerequisites remain host requirements.
- IPsec is selectable in central and node Cores dialogs and is a shared L2TP/IKEv2 dependency.
  Shared dependencies stay installed while another selected core needs them. GRE/IPsec changes
  preserve shared L2TP authentication/configuration; GRE peer public IPs can be edited and exported.
- Panel branding updates brand-aware login, Overview and subscription presentation. Modern and
  legacy inbound forms, responsive layouts, scoped menus and graphical Xray configuration remain available.
- External Proxy endpoints/configuration names are consistent between Info, copied links and
  subscription exports. Protocol profiles and device-specific configurations can be downloaded.
  Source-IP, session/device and download/upload speed controls are shown for supported protocols.

- WARP rejects failed or incomplete provider responses without replacing stored credentials or
  recording a failed license change. Requests have a timeout and bounded response size.

- Before a group client is created or a representative is charged, validate required connection fields for every selected managed inbound, including missing passwords, IDs, protocol-specific key formats and manually supplied device keys. Valid per-membership generated keys remain supported.

## Accounts, traffic, renewal and representatives

- Deleting an account by email from one of several inbounds now retains its shared
  traffic and saved IPs until the final membership is removed. The traffic row moves
  to a remaining inbound, so the final reseller refund uses the recorded consumption.
  Email-based deletion also reconciles the affected protocol daemon or WireGuard peers.
  `GET /panel/api/inbounds/multiDeleteCapability` lets bot clients detect this behavior;
  callers must still delete and verify each membership and handle partial failures.


- Users manages one account across several inbounds/locations with a central quota, expiry,
  credentials and subscription. Groups provide reusable assignments while preserving ownership
  and each membership's access switch. Shared Sub IDs may publish distinct accounts together;
  they do not merge those accounts or their separate quotas.
- Creating a listener does not require an existing group and does not create an account. Cipher
  changes, cloning and reused Add forms keep empty account rosters. Deleting and recreating the
  same listener name/port works; explicitly reattach the replacement to its group to restore users.
  Existing account credentials, subscription identity and current/lifetime usage are retained.
- Native restore and upgrade migrations retain shared account traffic even without a legacy
  home inbound, including Shadowsocks and parked accounts. Orphan cleanup preserves rows owned
  by an account. Removing an Xray outbound and rebuilding its configuration retain client usage.
- Overview counts unique accounts. Quota exhaustion and finite time expiry both affect depleted
  status. Subscription pages show effective state, actual quota, upload/download and available
  configurations, including representative-blocked accounts without mutating their records.
- New traffic is attributed to its inbound. Info displays measured inbound shares and any
  historical unattributed remainder separately. Old account-only records cannot reconstruct an
  exact historical split; updating retains those totals rather than inventing source attribution.
- **Renew**, in the client three-dot menu, clears current account/membership upload and download,
  starts the complete recorded package duration from now and enables the account. Traffic-only,
  time-only, combined and unlimited packages are supported. Legacy unknown durations ask for days
  and remember the answer. Quota, access, password, UUID, Sub ID, device keys and tunnel addresses remain.
- **Reset traffic**, also beside quota in the client editor, clears current usage without restarting
  expiry or enabling deliberately disabled access. Freeze/unfreeze preserves remaining time.
  Manual renewal is separate from automatic renewal. Lifetime representative accounting and
  cumulative node/core cursors remain, preventing refunds or double-billing from counter resets.
- Representative roles, own/all scopes, separate update/reset permissions and consumption-based
  limits apply throughout. Renewal requires both update and reset rights in the narrower scope.
  Existing prepaid accounts retain their billing rules. Exhausted representative policy still
  applies when a customer enabled switch is checked. Protected-owner operations remain separate.

## Dedicated location nodes

- A dedicated agent pairs to one central panel using outbound verified HTTPS. Initial installation
  activates no VPN core; install the selected cores and dependencies through the central node card.
  Account credentials, subscriptions and quota remain central. Multi-panel pairing is not included.
- Agent polling and the visible Nodes page refresh every second; host diagnostics normally refresh
  every five seconds separately. Unchanged snapshots avoid rewriting client tables, and changes
  reconcile affected cores. Commands show durable progress and remain pending until acknowledged.
- Central controls include start/stop/restart, core install/remove, runtime state and shared
  graphical/file configuration editing. Scoped node grants do not grant central owner operations.
- Cumulative sequenced reports survive updates and are accepted transactionally without billing
  retries twice. Online reports become stale after 35 seconds. A lost 90-second management lease
  stops the data plane while retaining counters; a fresh valid snapshot restores it.
- `install-node.sh` offers install/update, status, start, stop, restart, logs and confirmed removal.
  Existing pairing/counters survive updates; `--install` retains the direct scripted path.

## Thirteen languages and synchronized guides

English, Persian, Arabic, Spanish, Indonesian, Japanese, Brazilian Portuguese, Russian, Turkish,
Ukrainian, Vietnamese, Simplified Chinese and Traditional Chinese are included in the panel,
subscription browser page and built-in Telegram management bot. The built-in bot uses its configured language. The separate sales bot currently uses Persian. Terminal
installers remain English; the migration wizard supports Persian and English.

This stable update fixes concurrent HTML language mixing, regional-language/cookie fallback and
unnecessary first-page language reloads. Shared dialogs, pagination and calendars follow the web
language. Previously fixed English form explanations, tooltips, GRE instructions and validation
messages now use the thirteen catalogs. Technical enum values, units and configuration syntax remain intact.

There are now **13 complete root READMEs** with the same installation commands and release asset
names. The documentation index, new English/Persian operating guide, API/route reference, node,
offline, migration, renewal, security, architecture and feature guides match the stable source.
Historical proposals and dated test reports remain clearly identified and expandable.

## Installation and update

For a new central panel or an existing standard installation:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/deploy.sh -o deploy.sh
sudo bash deploy.sh
```

Back up first. Updates retain the database, credentials and settings. Use the exact scheme,
port and web path printed by installation; fresh installs use HTTP until TLS is configured.
Linux amd64/arm64, root, Bash and systemd are required. Ubuntu 24.04 and Debian 12/13 are
recommended targets; check the modules and packages needed by your deployed protocols.

For an existing paired node:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/install-node.sh -o install-node.sh
sudo bash install-node.sh
```

Choose install/update. A new node must instead use its pairing command from the central panel.
Update the central panel and each existing agent to use all current node controls.

For offline panel installation/update, transfer the matching binary, `install-offline.sh` and
`SHA256SUMS` together, then run:

```bash
sha256sum --ignore-missing -c SHA256SUMS
sudo bash install-offline.sh ./vpn-ui-amd64
# ARM64: sudo bash install-offline.sh ./vpn-ui-arm64
```

The optional apt question defaults to No, including EOF. Yes needs reachable repositories;
package failures are reported and local installation continues. `VPNUI_OFFLINE=1` disables
background downloads, public-IP lookup and geodata updates. OS modules/packages remain separate;
ACME issuance/renewal, WARP and intentional online updates still require internet.

## Downloads

| Asset | Purpose |
| --- | --- |
| `vpn-ui-amd64` | Full Linux x86-64 central panel |
| `vpn-ui-arm64` | Full Linux aarch64 central panel |
| `vpn-ui-node-amd64` | Linux x86-64 location agent |
| `vpn-ui-node-arm64` | Linux aarch64 location agent |
| `install-offline.sh` | Local central installation/update and rollback support |
| `install-node.sh` | Agent installation/update and management menu |
| `vpn-ui-auto-migration.zip` | PasarGuard conversion scripts/configuration |
| `SHA256SUMS` | Checksums for the seven downloadable artifacts above |

The installed central executable retains `/opt/vpn-ui/vpn-ui-amd64` on both architectures for
compatibility. Core filenames follow their real architecture. PasarGuard migration requires a
compatible installed destination with empty VPN accounts/inbounds; it preserves web/TLS settings
and supported identities, ownership, groups and subscription metadata. Source nodes are not imported.

## Verification and practical limits

The release workflow builds both architectures natively and checks accounting, renewal/access
preservation, representative billing/permissions, authentication/sessions, TLS/CA pinning,
node data paths, shared dependencies, offline install/update and rollback. It renders all catalog
messages and configuration literals, tests concurrent HTML locale isolation and mocked Telegram
commands, and exercises real browser UI in all thirteen languages. Go/dependency versions and
vulnerability scans are pinned in the build workflow; published binaries and checksums must
match the released source revision.

This is not certification of every protocol on every VPS/kernel/distribution. The separate
privileged Incus live-protocol matrix needs a prepared host. Node changes propagate asynchronously;
in-flight/concurrent traffic can briefly exceed a quota, and node session/IP limits are local.
A prolonged central outage interrupts node service after the lease expires. Plain GRE is
unencrypted without IPsec; PPTP is legacy; the embedded SSH proxy does not expose a root shell.
Keep backups, subscription tokens, credentials, TLS keys and node databases private.

Documentation: [all guides](https://github.com/admin6501/vpn-ui/blob/main/docs/INDEX.md),
[operating guide](https://github.com/admin6501/vpn-ui/blob/main/docs/PANEL-GUIDE.md),
[renewal](https://github.com/admin6501/vpn-ui/blob/main/docs/CLIENT-RENEWAL.md),
[nodes](https://github.com/admin6501/vpn-ui/blob/main/docs/NODES.md),
[offline setup](https://github.com/admin6501/vpn-ui/blob/main/docs/OFFLINE-INSTALL.md),
[API](https://github.com/admin6501/vpn-ui/blob/main/api-reference.md),
[translations](https://github.com/admin6501/vpn-ui/blob/main/docs/TRANSLATIONS.md).

## توضیح نسخه به فارسی

در جدول خروجی‌های Xray، آپلود و دانلود در دو خط و داخل ستون ترافیک نمایش داده می‌شوند؛
عرض ستون‌ها متعادل شده و جدول در صفحهٔ باریک اسکرول می‌شود. تست موفق بدون اطلاعات اختیاری
IP خروجی، دیگر هم‌زمان برچسب خطا نشان نمی‌دهد.

**این اولین نسخهٔ پایدار این فورک با شمارهٔ v1.0.0 است.** پنل مرکزی، عامل نود، نصب آنلاین/آفلاین
و ابزار مهاجرت همراه راهنماهای هماهنگ منتشر می‌شوند. پنل، ساب و ربات مدیریتی داخلی ۱۳ زبان دارند؛ رابط ربات فروش مستقل فارسی است؛ شش README
جاافتاده اضافه و هر ۱۳ راهنما هم‌ساختار شده‌اند. تداخل زبان درخواست‌های هم‌زمان، تشخیص زبان منطقه‌ای
و متن‌های ثابت فرم‌ها، هشدارها و راهنمای GRE اصلاح شده‌اند. اسکریپت ترمینال انگلیسی و مهاجرت فارسی/انگلیسی است.

ساخت اینباند به وجود گروه نیاز ندارد. تغییر رمزنگاری Shadowsocks، کلون یا فرمِ دوباره‌استفاده‌شده
کاربر تصادفی اضافه نمی‌کند. پس از حذف، ساخت دوباره با همان نام و پورت ممکن است؛ اینباند جدید را
دوباره به گروه قبلی اضافه کنید. حساب، ساب، رمز و مصرف کاربر حفظ می‌شوند.

پاک‌سازی قدیمی هنگام ریستور یا مهاجرت، مصرف حساب‌هایی را که اینباند اصلی نداشتند اشتباهی حذف
می‌کرد؛ این مسیر برای حساب‌های مرکزی، Shadowsocks و حساب‌های بدون عضویت اصلاح شده است.
حذف اوت‌باند و بازسازی تنظیمات Xray مصرف کاربران را حفظ می‌کند. مصرفی که قبلاً حذف شده، برای
بازیابی دقیق به بکاپ معتبر نیاز دارد؛ نصب نسخهٔ اصلاح‌شده به‌تنهایی اعداد گذشته را برنمی‌گرداند.

کاربران و گروه‌ها سهمیه و دسترسی مرکزی دارند. مصرف جدید بر اساس اینباند ثبت می‌شود و باقیماندهٔ
تاریخیِ بدون اطلاعات مبدأ جدا نشان داده می‌شود. تیک فعال به‌تنهایی محدودیت حجم، زمان، نماینده یا
عضویت را لغو نمی‌کند. دو حساب با Sub ID یکسان در ساب کنار هم‌اند ولی هویت و سهمیه‌شان یکی نمی‌شود.

دکمهٔ **تمدید** در منوی سه‌نقطه، مصرف جاری را صفر، مدت کامل بسته را از الان شروع و حساب را فعال
می‌کند؛ رمز، UUID، ساب، حجم بسته، کلید دستگاه، IP و دسترسی حفظ می‌شوند. مدت نامعلومِ قدیمی پرسیده
می‌شود. **ریست ترافیک** فقط مصرف را صفر می‌کند و زمان را از اول شروع نمی‌کند. فریز، روزهای باقی‌مانده
را نگه می‌دارد. شمارندهٔ مادام‌العمر نماینده و نود پاک نمی‌شود و قواعد نمایندگی برقرار می‌مانند.

نودها هر یک ثانیه همگام می‌شوند؛ اطلاعات تشخیصی معمولاً هر پنج ثانیه است. مراحل فرمان تا تأیید
عامل در انتظار می‌ماند. نصب اولیهٔ نود هیچ هسته‌ای را فعال نمی‌کند. IPsec انتخاب مستقل و وابستگی
مشترک L2TP/IKEv2 است. منوی اسکریپت نود نصب/آپدیت، وضعیت، کنترل سرویس، لاگ و حذف دارد.
هر نود به یک پنل متصل است؛ مجوز مدیریتیِ قطع‌شده پس از ۹۰ ثانیه سرویس VPN نود را متوقف می‌کند.

برای آپدیت پنل از فرمان `deploy.sh` بالا و برای نود موجود از `install-node.sh` استفاده کنید.
اول بکاپ بگیرید؛ اطلاعات موجود در آپدیت استاندارد حفظ می‌شوند. فایل مناسب معماری را دانلود و هش‌ها
را بررسی کنید. انتخاب No در سؤال apt نصب را محلی نگه می‌دارد؛ ماژول و بستهٔ سیستم‌عامل جدا لازم‌اند.
نصب موفق، تضمین اجرای همهٔ پروتکل‌ها روی هر میزبان نیست؛ بعد از آپدیت اتصال واقعی و ساب خودتان را تست کنید.

[راهنمای فارسی نصب](https://github.com/admin6501/vpn-ui/blob/main/README_FA.md) ·
[راهنمای فارسی کار با پنل](https://github.com/admin6501/vpn-ui/blob/main/docs/PANEL-GUIDE.fa.md) ·
[راهنمای فارسی نود](https://github.com/admin6501/vpn-ui/blob/main/docs/NODES.fa.md).

اصلاح مدیریت خطای WARP: پاسخ خطا یا ناقص سرویس باعث ذخیرهٔ اطلاعات نامعتبر یا ثبت موفقیت کاذب لایسنس نمی‌شود؛ زمان انتظار و اندازهٔ پاسخ محدود شده‌اند.

در ساخت کاربر گروهی، مشخصات اتصال همهٔ ورودی‌های انتخاب‌شده پیش از ساخت و کسر اعتبار بررسی می‌شوند و در صورت نقص یا مقدار نامعتبر، درخواست با نام ورودی و فیلد رد می‌شود.

</details>

<a id="guide-docs-tls-ca-pin-security-md"></a>
<details>
<summary>TLS certificate pinning security update</summary>

**Stable v1.0.0:** retain the pinned-CA hostname verification fixes and the release workflow's real TLS regressions. A configured CA fingerprint does not justify ignoring the destination name. This guide concerns outbound transport TLS; node pairing additionally uses verified HTTPS and an optional trusted CA file. See [Nodes](#guide-docs-nodes-md) and [security scope](#guide-security-md).

The release build requires Go 1.27.3 to include the crypto/x509 distrust update
for [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809). Both the panel and bundled
Xray build use the toolchain selected by the root go.mod and the core security
dependency patch.

The panel's Xray library is pinned to the first upstream revision fixing
[GO-2026-6651](https://pkg.go.dev/vuln/GO-2026-6651), commit
[64fada32b5b9](https://github.com/XTLS/Xray-core/commit/64fada32b5b9e6ae064a038fa0e4e2b766499bd5).
The separately built custom Xray fork retains its existing features and receives
the same fix through build/core/tls-ca-pin.patch and the Hysteria compatibility
patch. The submodule revision is unchanged.

Pinning a CA certificate must verify the peer's name as well as its chain. Set
serverName or verifyPeerCertByName, or use an outbound destination whose domain/IP
matches the certificate. gRPC and Hysteria now pass the outbound destination into
the shared TLS configuration. Exact leaf-certificate pinning keeps its existing
behavior, and Hysteria keeps its required HTTP/3 ALPN.

The release workflow tests missing/wrong names, matching names, explicit name
overrides, unrelated certificate chains and transport destination handling. Both
panel and embedded-core vulnerability scans remain required. Applying the patches
twice and building from a clean pinned checkout must produce the same fixed code.

</details>

<a id="guide-docs-translations-md"></a>
<details>
<summary>Thirteen-language interface — v1.0.0</summary>

The first stable release ships the same complete catalog in thirteen locales:

| Code | Language | Installation guide |
| --- | --- | --- |
| en-US | English | [README](README.md) |
| fa-IR | فارسی | [راهنما](README_FA.md) |
| ar-EG | العربية | [الدليل](README_AR.md) |
| es-ES | Español | [Guía](README_ES.md) |
| id-ID | Bahasa Indonesia | [Panduan](README_ID.md) |
| ja-JP | 日本語 | [ガイド](README_JA.md) |
| pt-BR | Português (Brasil) | [Guia](README_PT_BR.md) |
| ru-RU | Русский | [Руководство](README_RU.md) |
| tr-TR | Türkçe | [Kılavuz](README_TR.md) |
| uk-UA | Українська | [Посібник](README_UK.md) |
| vi-VN | Tiếng Việt | [Hướng dẫn](README_VI.md) |
| zh-CN | 简体中文 | [指南](README_ZH.md) |
| zh-TW | 繁體中文 | [指南](README_ZH_TW.md) |

## What follows the selected language

Panel pages, subscription browser presentation, forms, explanations, dialogs and shared component
controls use the selected web language. The built-in management Telegram bot uses the language configured in its
settings, not a different automatic language for every chat. Terminal installers/menu output is
English; the migration wizard offers Persian and English. Protocol identifiers, enum values,
configuration examples, file paths, app names, command names and raw backend diagnostics keep their
required technical syntax. Original third-party documentation retains its upstream language.

The middleware resolves a valid language cookie first, then `Accept-Language`; unknown languages
fall back to English. Regional aliases such as `fa_IR`, `pt-PT` and `zh-HK` resolve to supported
locales. Traditional Chinese includes `zh-Hant`, Hong Kong and Macao variants. The browser uses
the canonical server-rendered language and does not reload a correct first page merely to save a
cookie. Changing the selector explicitly reloads the page in the chosen language.

Each production HTML renderer has thirteen bounded template instances with language-specific
translation functions. Concurrent panel and subscription requests cannot change each other's
language through a mutable global localizer. Development templates still reload edited files.
Bot/catalog reloads swap complete localizers rather than exposing a half-loaded catalog.

Ant Design Vue dialogs, empty states, pagination and date/time pickers use the same language.
Component and calendar assets are bundled locally. Registering calendar locales preserves the
existing Moment default so network date formats do not change accidentally. The HTML `lang`
attribute describes the actual selected locale.

## Catalog requirements and checks

Every file in `web/translation` must contain the complete English key set. Add labels, tooltips,
alerts, validation, prompts and bot messages in every language; there is no deferred English-only
key list. Preserve `{{ .Variable }}` names, configuration literals such as `stop=N`/`N=min-max`,
address ranges, units and enum values. Translate a complete sentence rather than concatenating
separately translated grammar fragments. Put human translations in catalogs, not form enum values.

```bash
go test ./web -run 'TestTranslationsAreValidToml|TestTranslationKeyParity|TestAllLocaleMessagesRenderAndPreserveVariables|TestTranslationTemplateReferencesAndConfigurationLiterals|TestComponentLocaleCoverage' -count=1
go test -race ./web/locale ./web/service -run 'TestHTMLLocale|TestRequestLanguage|TestBotLocaleReload|TestTelegramAllLanguages' -count=1
node test_unit/language_selection_test.cjs
python3 test_unit/documentation_test.py
```

The browser checks in the [release workflow](.github/workflows/release.yml) open Overview,
settings, Users, Inbounds, node creation/configuration and subscriptions in all thirteen locales.
They exercise real shipped Vue/components and fail on JavaScript errors. Catalog checks execute
every translated message, compare interpolation variables and detect unresolved translation tokens;
reference checks detect template keys missing from English. Mock Telegram tests send commands only
to a local test server. The thirteen READMEs share executable code blocks, release filenames and
language navigation; their relative links are checked too.

Automated completeness is not proof of perfect prose. Review terminology and technical meaning
when editing translations, especially bits versus bytes, reset versus renewal, disabled access,
TLS warnings and protocol-specific default values. For current operation see the
[panel guide](#guide-docs-panel-guide-md) or [راهنمای فارسی](#guide-docs-panel-guide-md).

The separate [sales bot](#guide-telegram-bot-readme-sales-bot-md) currently has a Persian interface; it does not share the panel bot language selector.

</details>

<a id="guide-docs-connection-lifetimes-fa-md"></a>
<details>
<summary>مهلت اتصال‌ها در هستهٔ فعلی</summary>

**نسخهٔ پایدار v1.0.0:** تنظیمات زمان اتصال را از حجم/روز اشتراک جدا در نظر بگیرید.
تمدید یا ریست ترافیک، timeout شبکه را تغییر نمی‌دهد. مسیر copy بومی ممکن است مهلت داخلی متفاوتی
از policy عمومی داشته باشد؛ پیش‌فرض‌های زیر به معنی تضمین زمان قطع یکسان برای همهٔ پروتکل‌ها نیستند.
نتایج loopback با آزمون واقعی اینترنت و تانل یکسان نیست. [معماری](#guide-docs-architecture-md).

هنگام ساخت کانفیگ Xray، مقادیر زیر فقط برای فیلدهای بدون مقدار اضافه می‌شوند:

| تنظیم                                   | پیش‌فرض           |
| --------------------------------------- | ----------------- |
| `policy.levels.*.connIdle`              | ۱۲۰ ثانیه         |
| `uplinkOnly` / `downlinkOnly`           | ۱ ثانیه           |
| `streamSettings.sockopt.tcpUserTimeout` | ۱۲۰۰۰۰ میلی‌ثانیه |
| `tcpKeepAliveIdle`                      | ۶۰ ثانیه          |
| `tcpKeepAliveInterval`                  | ۱۵ ثانیه          |

مقادیر صریح کانفیگ، از جمله صفر، حفظ می‌شوند. معنای صفر برای هر گزینه طبق Xray است؛ برای مثال صفر در
`tcpUserTimeout` مهلت سوکت را غیرفعال می‌کند، اما صفر در مهلت‌های نشست همان معنا را ندارد. برای
تنظیم مهلت بی‌فعالیتی، قالب کانفیگ Xray را ویرایش کنید. گزینه‌های سوکت ورودی و خروجی در فرم مربوط به
آن‌ها قابل تنظیم‌اند.

پچ کپی بافرشدهٔ آزمایشی به درخواست مالک پروژه حذف شده است و هسته از مسیر مستقیم قبلی استفاده می‌کند.
این مسیر می‌تواند `connIdle` را به ۲۴ ساعت تغییر دهد؛ بنابراین مهلت بی‌فعالیتی ۱۲۰ ثانیه برای همهٔ
مسیرهای TCP تضمین نمی‌شود. مهلت سوکت `tcpUserTimeout` مستقل از این مسیر باقی می‌ماند و برای صف TCP
تأییدنشده/پنجرهٔ بسته کاربرد دارد.

بررسی بی‌فعالیتی Xray دوره‌ای است؛ در مسیرهایی که مهلت تنظیم‌شده را رعایت می‌کنند، پیش‌فرض ۱۲۰ ثانیه
معمولاً حدود ۲ تا ۴ دقیقه طول می‌کشد؛ این زمان برای مسیر مستقیم TCP تضمین نمی‌شود. `tcpUserTimeout`
برای دادهٔ TCP تأییدنشده یا پنجرهٔ دریافت بسته کاربرد دارد؛ پُر بودن لحظه‌ای صف به‌تنهایی باعث بستن
اتصال نمی‌شود.

UDP تأیید دریافت ندارد. نشست بدون فعالیت مهلت می‌گیرد؛ اگر بسته‌ها همچنان مبادله شوند، برای تشخیص
مرده بودن کلاینت باید از heartbeat همان پروتکل استفاده کرد. سوکت شنوندهٔ UDP و حالت TCP `TIME_WAIT`
اتصال کاربرِ قابل‌حذف محسوب نمی‌شوند.

شمارندهٔ TCP صفحهٔ اصلی فقط سوکت‌های `ESTABLISHED` را می‌شمارد. شمارندهٔ UDP تعداد سوکت‌های کل
میزبان را نشان می‌دهد، نه تعداد کاربران یا نشست‌های VPN. سربرگ فایل‌های `/proc` شمرده نمی‌شود.

این تغییرات تنظیمات عمومی `sysctl` میزبان، صف شبکه و هسته‌های مستقل مانند OpenVPN/ocserv را تغییر
نمی‌دهند. تست با هستهٔ واقعی روی loopback انجام شده است: حفظ اتصال فعال TCP/UDP، بسته‌شدن سوکت خروجی
UDP پس از بی‌فعالیتی و آزادشدن صف TCP مقصدی که داده را نمی‌خواند. برای کوتاه‌شدن تست، مهلت‌های
آزمایشی یک ثانیه‌اند. وضعیت سرور واقعی باید پس از به‌روزرسانی بررسی شود.

**منابع:** [سیاست اتصال‌ها](web/service/connection_policy.go)،
`third_party/Xray-core/proxy/proxy.go`،
[آزمایش‌های سیاست اتصال](web/service/connection_policy_test.go).

[فهرست مستندات](#documentation).

</details>

<a id="guide-docs-history-fa-md"></a>
<details>
<summary>تاریخچهٔ توسعه و اولین انتشار پایدار</summary>

`v1.0.0` اولین نسخهٔ پایدار این فورک است؛ شماره‌نسخه‌ها و نتایج قدیمیِ داخل طرح‌ها، انتشار پایدار قبلی این فورک محسوب نمی‌شوند.
مرجع تاریخچهٔ زیر، کامیت `42c92d6a0c8d2349654e3a7338608c1fedb45dcd` پیش از هماهنگ‌سازی مستندات و ترجمه‌های نسخهٔ پایدار است.
تعداد کامیت‌های قابل دسترسی در آن نقطه: **40**. برای وضعیت منتشرشده، [یادداشت نسخه](#guide-docs-release-notes-v1-0-0-md) و [ریلیز GitHub](https://github.com/admin6501/vpn-ui/releases/tag/v1.0.0) مرجع‌اند.

عنوان‌های جدول، پیام واقعی کامیت‌ها هستند و ادعای اجرای دوبارهٔ آزمون‌های تاریخی ندارند. ۱۰۰ کامیت آخر:

| کامیت | تاریخ | تغییر ثبت‌شده |
| --- | --- | --- |
| 42c92d6 | 2026-10-21 | Merge pull request #28 from admin6501/feat/client-renew |
| ce5be79 | 2026-10-21 | Add client renewal preserving quota, credentials and inbound access |
| 466fc1a | 2026-10-21 | Merge pull request #27 from admin6501/fix/go1273-xray-ca-pinning |
| 4bc3e33 | 2026-10-21 | Fix Go certificate distrust and Xray CA pinning release vulnerabilities |
| a2bd114 | 2026-10-21 | Merge pull request #26 from admin6501/fix/node-menu-ci-portability |
| d0c5675 | 2026-10-21 | Keep node menu regression tests portable on release runners |
| 536b851 | 2026-10-21 | Merge pull request #25 from admin6501/fix/node-sync-ipsec-menu |
| 41efe7b | 2026-10-21 | Speed up node synchronization and add IPsec selection and node menu |
| 8ea9ad8 | 2026-10-19 | Merge pull request #24 from admin6501/fix/gre-peer-public-ip-editor |
| 0d0632c | 2026-10-19 | Allow editing GRE peer router public IPs from setup |
| 1277d76 | 2026-10-19 | Merge pull request #23 from admin6501/fix/brand-reset-browser-workflow |
| a7288f0 | 2026-10-19 | Run branding and client reset browser checks with Playwright setup |
| 21249ca | 2026-10-19 | Merge pull request #22 from admin6501/fix/gre-l2tp-client-tools-brand |
| a279a30 | 2026-10-19 | Fix GRE/L2TP coexistence and add edit reset and panel branding |
| fea02c3 | 2026-10-19 | Merge pull request #21 from admin6501/fix/blocked-client-disable |
| f0df53c | 2026-10-19 | Fix manual client disable while representative is blocked |
| 0cb6722 | 2026-10-18 | Merge pull request #20 from admin6501/fix/subscription-browser-page |
| 92d6387 | 2026-10-18 | fix: preserve subscription page data during representative suspension |
| da21a93 | 2026-10-18 | Merge pull request #19 from admin6501/fix/preserve-representative-username-case |
| 0b1f622 | 2026-10-18 | fix: preserve administrator and representative username spelling |
| 4d149ba | 2026-10-16 | Merge pull request #18 from admin6501/fix/expired-includes-exhausted-quota |
| 2390b1c | 2026-10-16 | Count quota-exhausted accounts as expired |
| bb7e673 | 2026-10-16 | Merge pull request #14 from admin6501/fix/first-navigation-and-config-names |
| 0a5a2f4 | 2026-10-16 | Fix initial panel navigation and preserve inbound names in shared configs |
| c4f5db4 | 2026-10-16 | Merge pull request #13 from admin6501/fix/panel-refresh-performance |
| d777831 | 2026-10-16 | Reduce traffic write contention and repair panel refresh lifecycle |
| 5a24db0 | 2026-10-16 | Merge pull request #12 from admin6501/fix/exact-inbound-traffic |
| acc015f | 2026-10-16 | Record exact Xray membership traffic and retain concurrent meters |
| 663ec8c | 2026-10-16 | Merge pull request #11 from admin6501/fix/account-info-shared-traffic |
| c827618 | 2026-10-15 | Run account usage regressions before publishing release assets |
| 2c3a965 | 2026-10-15 | Fix duplicated shared traffic in account info breakdown |
| 95acc0c | 2026-10-15 | Merge pull request #10 from admin6501/fix/repeated-native-backup-restore |
| 262da51 | 2026-10-15 | Complete repeated native restores within the original authorized request |
| dc958ee | 2026-10-15 | Merge pull request #9 from admin6501/fix/representative-role-group-defaults |
| f0dd663 | 2026-10-15 | Preselect allowed representative groups when choosing a role |
| 8655c5c | 2026-10-15 | Merge pull request #8 from admin6501/fix/admin-group-permissions-and-access |
| 83500c2 | 2026-10-15 | Assign administrator groups and delegate independent group permissions |
| a043ac9 | 2026-10-15 | Merge pull request #7 from admin6501/fix/representative-overview-connection-counts |
| f764a80 | 2026-10-15 | Preserve representative Overview TCP and UDP connection counts |
| 5fd5940 | 2026-10-15 | Merge pull request #6 from admin6501/fix/imported-groups-representative-access |

[راهنمای فعلی پنل](#guide-docs-panel-guide-md) · [فهرست مستندات](#documentation)

</details>

<a id="guide-docs-v1-0-0-panel-update-fa-md"></a>
<details>
<summary></summary>

# یادداشت به‌روزرسانی VPN-UI

- مشخصات دستگاه‌ها و مرورگرهای مورد اعتماد در Account Security از رنگ‌های تم پنل استفاده می‌کنند و در حالت روشن و تیره خواناترند.
- فیلدهای سرعت دانلود و آپلود پس از آستانه مصرف منصفانه فضای جداگانه دارند. عنوان‌ها در عرض‌های کوچک و بزرگ خوانا می‌مانند.
- انتخاب واحد سرعت در تنظیمات کلاینت با بخش Limit Speed هماهنگ شده است. هر MB/s معادل ۸ Mbps است. فرم مقدار و واحد انتخاب‌شده را هنگام باز کردن دوباره تنظیمات نمایش می‌دهد.
- رنگ‌بندی بخش‌های Activity، گروه‌ها، Nodeها، تنظیمات پنل، پیکربندی Xray و Balancers با تم پنل هماهنگ‌تر شده است.
- ترجمه‌های رابط پنل و پیام‌های ربات تلگرام تکمیل شده‌اند. تغییرات ربات شامل فهرست کلاینت‌ها، جزئیات اتصال، اعلان‌های تمدید، پیام‌های اتصال تلگرام و راه‌های تماس با پشتیبانی است.

- نام میزبان در گزارش پشتیبان تلگرام یک‌بار نمایش داده می‌شود.

</details>

<a id="guide-flowchart-en-md"></a>
<details>
<summary>How the VPN backends interact with Xray-core</summary>

**v1.0.0 scope:** these diagrams show VPN data/control paths. Account/group authority and per-request localization are described in [architecture](#guide-docs-architecture-md); dedicated location polling, counters and lease behavior are in [Nodes](#guide-docs-nodes-md). Read the [panel guide](#guide-docs-panel-guide-md) for current operation. The diagrams do not certify live connectivity on every host.

The VPN backends don't route traffic themselves. They only **terminate the tunnel** (or, for the
relays, the client's connection) and hand every client's packets to **Xray-core**, which does the
per-account routing, limits and egress. The bridge is an nftables **TPROXY/REDIRECT** hop into a
**dokodemo-door** inbound that the panel writes into the Xray config; the relays use a loopback
**socks** inbound instead.

The diagram illustrates the main daemon, kernel and relay paths rather than a complete protocol
inventory. GRE uses its managed interface and nftables path; see [GRE](web/service/gre.go).

The main branches are:

- **Daemon-backed tunnels** (procmgr children): PPTP, L2TP (RAW), L2TP/IPsec, OpenVPN, OpenConnect,
  SSTP and IKEv2. `pptpd`, `xl2tpd`, `openvpn`, `ocserv`, `accel-ppp` (SSTP) and `charon` (IKEv2
  plus the IPsec leg of L2TP/IPsec) run as panel child processes and bring up a `ppp0`/`tun0`
  interface holding a pool IP.
- **In-kernel, no daemon**: WireGuard (C) on the in-tree `wireguard` module, and AmneziaWG on the
  out-of-tree `amneziawg` module that the panel builds on the host with **DKMS**. The panel programs
  the peers directly and the kernel brings up `wgc0`/`awg0`. Both authenticate by public key, so
  **RBridge** supplies the session record, traffic accounting and User Limit that RADIUS would
  otherwise provide.
- **Userspace relays** (no tunnel, no pool IP): MTProto Proxy (`telemt`) and SSH (a gateway written
  into the binary itself). They terminate the client's connection and re-emit it into Xray's
  loopback **socks** inbound with the account as the socks username, so routing keys on that
  username rather than on a source IP.

```mermaid
flowchart TB
  Client["VPN Client<br/>(L2TP/IPsec · PPTP · OpenVPN · OpenConnect · SSTP · IKEv2)"]
  KClient["Key-based VPN Client<br/>(WireGuard (C) · AmneziaWG)"]
  RClient["Relay Client<br/>(Telegram over MTProto · ssh -D dynamic SOCKS)"]

  subgraph PANEL["vpn-ui panel (root process)"]
    PROC["procmgr<br/>supervises the daemons"]
    RAD["in-binary RADIUS<br/>127.0.0.1:1812 auth · :1813 acct"]
    HOOK["OpenVPN hooks<br/>auth / connect / disconnect / evict"]
    RB["RBridge sweeper<br/>sessions + quota + User Limit<br/>for the key-based protocols"]
    SSHSRV["in-binary SSH gateway<br/>no daemon, no bundle"]
    CONF["writes Xray config:<br/>dokodemo-door inbound +<br/>per-account source-IP routing"]
    STAT["reads Xray stats (gRPC)<br/>enforces traffic / device limits"]
  end

  subgraph DAEMON["Bundled VPN daemons (procmgr children)"]
    D["xl2tpd · pptpd · openvpn · ocserv<br/>accel-ppp (SSTP) · charon (IKEv2 + L2TP/IPsec)"]
    MT["telemt (MTProto Proxy)<br/>userspace relay: no tunnel, no pool IP"]
  end

  subgraph KERNEL["Linux kernel data plane"]
    IFACE["ppp0 / tun0 / wgc0 / awg0<br/>client is assigned a pool IP"]
    NFT["nftables mark:<br/>UDP → TPROXY · TCP → REDIRECT"]
    RULE["ip rule fwmark 1 → table 100"]
  end

  subgraph XRAY["Xray-core (bundled, panel-managed)"]
    DOKO["dokodemo-door inbound<br/>sockopt tproxy, mark 255"]
    SOCKS["socks inbound (loopback)<br/>tag = MTProto / SSH inbound<br/>username = account"]
    ROUTE{"routing:<br/>match source IP → account<br/>or socks username → account"}
    OUT["outbound<br/>freedom / proxy / WARP"]
  end

  NET["Internet"]

  %% control plane
  Client -->|"tunnel + credentials"| D
  KClient -.->|"public-key handshake, in-kernel<br/>wireguard / amneziawg (DKMS), no daemon"| IFACE
  RClient -->|"obfuscated2 / dd / FakeTLS secret"| MT
  RClient -->|"username + password (checked in-process, no RADIUS)"| SSHSRV
  D -.->|"MS-CHAPv2 Access-Request"| RAD
  RAD -.->|"Accept + pool IP"| D
  D -.->|"user-pass / client-connect"| HOOK
  HOOK -.->|"lease per-account IP"| D
  RB -.->|"poll peers, evict over-limit devices"| IFACE
  RB -.->|"reconcile into the session registry"| RAD
  PROC --- D
  PROC --- MT
  CONF --> DOKO
  CONF --> ROUTE

  %% data plane
  D -->|"decapsulated packets"| IFACE
  IFACE --> NFT --> RULE --> DOKO
  DOKO --> ROUTE --> OUT --> NET
  MT -->|"relayed TCP, socks user = account"| SOCKS
  SSHSRV -->|"direct-tcpip → socks CONNECT · udpgw → socks UDP ASSOCIATE<br/>socks user = account"| SOCKS
  SOCKS --> ROUTE

  %% accounting + return
  OUT -.->|"per-account counters"| STAT
  MT -.->|"per-account octets (Prometheus scrape)"| STAT
  SSHSRV -.->|"per-account octets (in-process counters)"| STAT
  STAT -.->|"disconnect over-limit"| RAD
  NET -.->|"replies (symmetric path back)"| OUT
```

## Walkthrough

1. **Connect & authenticate.** How this happens depends on the protocol class. The daemon-backed
   tunnels dial in to their matching bundled daemon (all supervised by the panel's `procmgr`): L2TP,
   PPTP, SSTP, OpenConnect and IKEv2 in its `eap-mschapv2` mode authenticate through the **in-binary
   RADIUS** server (SQLite-backed, keyed by Calling-Station-Id), while OpenVPN goes through the
   panel's `openvpn-auth` hook. WireGuard (C) and AmneziaWG do a public-key handshake in the kernel
   with no daemon and no round-trip at all, as do the IKEv2 `psk` and `eap-tls` modes. The relays
   authenticate on their own terms: MTProto on the proxy secret, SSH on a username and password
   checked in-process.
2. **Address assignment.** On accept, the account gets a **source IP** from the inbound's pool (a
   block of consecutive IPs for multi-device _User Limit_ K), and the client's `ppp0`/`tun0`
   interface comes up with that IP. For WireGuard (C) and AmneziaWG the panel instead hands out one
   config, one keypair and one `wgc0`/`awg0` tunnel IP per device slot. The relays are the
   exception: they never allocate a pool IP, because there is no tunnel to number.
3. **Redirect into Xray.** For everything that owns an interface, nftables intercepts the client's
   traffic there: **UDP via TPROXY, TCP via REDIRECT** (the split avoids the IP_TRANSPARENT-on-IPv6
   bug), marking packets so `ip rule fwmark 1 → table 100` steers them into Xray's **dokodemo-door**
   inbound. The relays skip this hop entirely and speak to Xray's loopback **socks** inbound
   directly.
4. **Route by user.** Each VPN inbound has a paired dokodemo-door inbound that the panel injects
   into the Xray config. Xray **matches the packet's source IP to the account** and applies its
   rule, then picks an outbound (freedom, a proxy, or WARP). For the relays the same decision is
   made from the **socks username**, which carries the account.
5. **Egress & return.** The outbound sends to the internet; replies return symmetrically back
   through Xray, then the daemon or the kernel interface, and finally the client.
6. **Accounting & limits.** The panel polls Xray's **stats API over gRPC** for per-account usage;
   when a quota, expiry or device limit is hit it disconnects the client (via RADIUS or the OpenVPN
   hooks). MTProto is metered from a Prometheus scrape of `telemt` and SSH from in-process counters,
   since neither has traffic on an interface to count.
7. **RBridge, for the key-based protocols.** WireGuard (C), AmneziaWG and the IKEv2 `psk` /
   `eap-tls` modes never make a RADIUS round-trip, so on their own they would have no session
   record, no accounting and no User Limit. Once per traffic tick the **RBridge** sweeper polls
   their live peers and SAs, enforces quota, disable and the per-account **User Limit** K (evicting
   the losers), then reconciles the survivors into the very same RADIUS session registry and
   nftables accounting the RADIUS protocols already use.

[Documentation index](#documentation) · [Host prerequisites](#guide-docs-offline-install-md).

</details>

<a id="guide-gre-plan-md"></a>
<details>
<summary>GRE operation</summary>

## v1.0.0: current behavior

Enter each router peer public IP in the client editor when pinning it. A blank address permits supported dynamic raw-GRE learning; FOU needs a pinned peer. Preserve a host route to the outer server through the original physical gateway before routing the default into GRE. GRE is IP protocol 47, not TCP/UDP port 47. Plain GRE is unencrypted. Optional IPsec shares strongSwan with L2TP/IKEv2; enabling one inbound must preserve other protocols and their authentication configuration.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/gre.go](web/service/gre.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/gre-plan.md).

</details>

<a id="guide-ikev2-plan-md"></a>
<details>
<summary>IKEv2 and shared IPsec</summary>

## v1.0.0: current behavior

IPsec is a selectable shared engine and a required dependency for IKEv2/L2TP. Choose the authentication mode offered by the current form and use its exported identities/certificates. Do not overwrite the shared strongSwan configuration with a separate generic VPN script. Removal retains dependencies while another installed core needs them. Verify real host UDP/IPsec reachability independently of a running process.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/ikev2.go](web/service/ikev2.go) ·
[web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ikev2-plan.md).

</details>

<a id="guide-inbound-list-plan-md"></a>
<details>
<summary>Inbound and user pages</summary>

## v1.0.0: current behavior

Inbounds manages listeners, location and protocol settings; Users manages accounts across memberships. Overview counts unique accounts. Modern and legacy inbound dialogs remain supported through the panel preference. Client Info, exports and subscription views use current effective access and external endpoint data. The client menu includes Renew; the edit form includes traffic reset beside quota.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/html/inbounds.html](web/html/inbounds.html) ·
[web/assets/js/model/inbound.js](web/assets/js/model/inbound.js) ·
[web/inbound_translation_test.go](web/inbound_translation_test.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/inbound-list-plan.md).

</details>

<a id="guide-ip-limiter-plan-md"></a>
<details>
<summary>Source-IP limiting</summary>

## v1.0.0: current behavior

Enabled account policy is enforced in the data path, with reject-new or evict-oldest behavior. Visible source addresses are counted, so NAT clients share one address. Admission, eviction and policy reload are checked separately. A limit on one node is not a globally atomic session lock across locations. Speed and quota policies remain separate.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/iplimit.go`

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ip-limiter-plan.md).

</details>

<a id="guide-management-cli-plan-md"></a>
<details>
<summary>Management CLI</summary>

## v1.0.0: current behavior

Run sudo vpn-ui for the panel management menu. Use its installed status, login recovery, update and removal options. Standard online update uses deploy.sh and retains the database. For nodes, running install-node.sh opens install/update, status, start, stop, restart, logs and confirmed removal; --install preserves direct scripted update. Existing pairing and counters survive an update. A fresh node must use the pairing command from the central panel. Terminal menu text is English.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/management-cli-plan.md).

</details>

<a id="guide-migration-install-migration-fa-md"></a>
<details>
<summary>بسته مهاجرت فقط اسکریپت‌ها و پیکربندی پیش‌فرض را دارد؛ هیچ باینری پنل یا ابزار اجرایی داخل آن نیست.</summary>

## سازگاری اولین نسخهٔ پایدار

مقصد `v1.0.0` است؛ پنل/ساب/ربات ۱۳ زبان دارند و خود ابزار مهاجرت فارسی و انگلیسی است.
`install.sh` دانلود آنلاین انجام می‌دهد؛ برای سرور آفلاین، ZIP ریلیز را منتقل و `migrate.sh` را محلی اجرا کنید.
حساب‌ها، گروه‌ها و مالکیت‌های پشتیبانی‌شده منتقل می‌شوند؛ نودهای PasarGuard منتقل نمی‌شوند.
رمزهای هش‌شده قابل بازیابی به متن ساده نیستند. مدت اصلی بستهٔ قدیمی ممکن است معلوم نباشد؛
تمدید دستی در این حالت تعداد روز را می‌پرسد. مصرف تاریخیِ بدون شناسهٔ اینباند قابل بازسازی دقیق نیست.
بکاپ سازگار، مرور کانفیگ و تست پروتکل‌های مورد استفاده بعد از انتقال لازم است.
[راهنمای کاربران و مصرف](#guide-docs-panel-guide-md) و [قواعد تمدید](#guide-docs-client-renewal-md).
نسخه سازگار admin6501/vpn-ui باید از قبل نصب باشد. اسکریپت از ساختار دیتابیس همان پنل استفاده می‌کند
و فایل اجرایی را تغییر نمی‌دهد.

The migration package contains scripts and default configuration only. A compatible admin6501/vpn-ui
panel must already be installed. Migration uses its database schema and leaves the installed binary
untouched.

## نصب و اجرای خودکار / Automatic migration

پنل vpn-ui باید از قبل روی Linux amd64 / arm64 نصب شده و فاقد کاربر و ورودی باشد. با root اجرا کنید:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh)
```

اسکریپت زبان فارسی یا انگلیسی و مسیر کامل بکاپ را می‌پرسد، بسته آخرین انتشار را دانلود و SHA256 را
بررسی می‌کند. از نصب قبلی بکاپ می‌گیرد و در صورت شکست، آن را بازمی‌گرداند. رمز ورود همان رمز مدیر
اصلی پاسارگارد است.

vpn-ui must already be installed on Linux amd64 / arm64 with no accounts or inbounds. Run the command above
as root, choose Persian or English, then enter the full backup path. The installer downloads and
verifies the release bundle. Migration backs up the existing installation and rolls back on failure.
Sign in using the imported main administrator's existing PasarGuard password.

For unattended use / اجرای بدون پرسش:

```bash
VPNUI_MIGRATION_LANG=en bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/install.sh) /root/backup.zip
```

# مهاجرت خودکار نصب خالی vpn-ui

بستهٔ اسکریپت‌ها را روی سرور مقصد Linux amd64 / arm64 استخراج کنید؛ Python 3 و unzip باید از قبل نصب باشند.
vpn-ui باید قبلاً نصب شده، خالی و دامنه و گواهی‌های پنل و اشتراک آن تنظیم شده باشند. فقط نصب‌های
systemd پشتیبانی می‌شوند. گواهی‌های فعلی در محل خود می‌مانند؛ فایل بکاپ دیتابیس حاوی خود گواهی‌ها
نیست.

```bash
chmod +x migrate.sh
sudo bash migrate.sh --dry-run /path/to/pasarguard-backup.zip
sudo bash migrate.sh /path/to/pasarguard-backup.zip
```

بدون آرگومان، مسیر بکاپ را می‌پرسد. اجرای واقعی سرویس را موقتاً متوقف، از دیتابیس و فایل اجرایی مقصد
بکاپ گرفته و دیتابیس تبدیل‌شده را جایگزین می‌کند؛ باینری نصب‌شده تغییر نمی‌کند. هسته‌ها و فایل‌های
گواهی نصب موجود باقی می‌مانند. در خطای تبدیل یا راه‌اندازی اولیه، برای بازگرداندن دیتابیس و فایل
اجرایی قبلی تلاش می‌کند. محل بکاپ بازگشت و گزارش‌ها چاپ می‌شود. وضعیت active سرویس به‌تنهایی تضمین
صحت اتصال VPN نیست؛ اتصال و لینک اشتراک را بعد از اجرا بررسی کنید.

نام ادمین اصلی در پایان چاپ می‌شود. رمز او همان رمز پاسارگارد است؛ اسکریپت رمز جدید نمی‌سازد و هش را
به رمز تبدیل نمی‌کند. همهٔ حساب‌های مدیران مبدأ، مالکیت کاربران و توکن‌های اشتراک مطابق مبدل منتقل
می‌شوند. دامنهٔ جدید یعنی URL جدید؛ توکن حفظ می‌شود. مسیر اشتراک مقصد را مطابق مسیر مورد استفادهٔ
کاربران تنظیم کنید.

اگر نام سرویس یا مسیرها متفاوت‌اند:

```bash
sudo env VPNUI_SERVICE=my-panel.service \
 VPNUI_BINARY=/opt/vpn-ui/vpn-ui-amd64 \
 VPNUI_DATABASE=/opt/vpn-ui/vpn-ui.db \
 bash migrate.sh /path/to/backup.zip
```

این نسخه آزمایشی است. اجرای dry-run تبدیل نمونه و نحو Bash تست شده؛ نصب و بازگشت واقعی روی سرور
systemd آزمایش نشده است. محدودیت‌های مبدل و عدم هم‌ارزی کامل نمایندگی همچنان برقرارند. از بکاپ تازهٔ
پاسارگارد استفاده کنید.

## اجرای آفلاین / Offline migration

بستهٔ `vpn-ui-auto-migration.zip` را روی دستگاه دارای اینترنت دانلود و به سرور منتقل کنید. پس از نصب
پنل و فراهم کردن Python 3 و unzip، بسته را استخراج و `bash migrate.sh /path/to/backup.zip` را اجرا
کنید. برای حالت آفلاین از `install.sh` استفاده نکنید؛ آن اسکریپت بسته را از اینترنت دانلود می‌کند.

Transfer and unzip the release migration package, then run `bash migrate.sh /path/to/backup.zip`
with the compatible panel, Python 3 and unzip already installed. `install.sh` is the online
downloader, not an offline installer.

## ترمیم شمارنده‌های حذف‌شده پس از مهاجرت

ابتدا پنل را با `deploy.sh` به‌روز کنید. اگر پس از حذف ورودی، حجم کاربران نامحدود
نمایش داده می‌شود و جدول مصرف خالی شده است، ابزار زیر فقط ردیف‌های گمشده را
از اطلاعات اصلی پاسارگارد و مصرف باقی‌ماندهٔ ورودی‌ها بازسازی می‌کند:

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/migration/repair.sh)
```

ابزار سرویس را موقتاً متوقف می‌کند، بکاپ خصوصی می‌گیرد و سرویس قبلاً فعال را
دوباره راه‌اندازی می‌کند. حساب‌ها، مالکیت، رمزها، توکن‌ها و شمارنده‌های موجود
تغییر نمی‌کنند. مسیر غیرپیش‌فرض دیتابیس را به‌عنوان آرگومان اول بدهید.
مصرف جدیدی که تنها روی ورودی حذف‌شده ثبت شده بود از این دیتابیس قابل بازیابی
دقیق نیست؛ برای آن بکاپ قبل از حذف لازم است. اجرای مجدد ابزار ردیف موجود را
بازنویسی نمی‌کند. ابزار را هم‌زمان با یک سرویس دیگر که همین دیتابیس را می‌نویسد
اجرا نکنید.

برای کاربران واردشده، پنل توکن سازگار با قالب پاسارگارد نمایش می‌دهد. لینک‌های
قبلاً صادرشده همچنان معتبرند. زمان صدور دقیق لینک قدیمی در بکاپ ذخیره نشده،
بنابراین متن توکن نمایش‌داده‌شده الزاماً با توکن قدیمی یکسان نیست. چرخاندن
توکن کاربر، اعتبار توکن‌های قبلی همان کاربر را لغو می‌کند.

</details>

<a id="guide-multi-inbound-client-plan-md"></a>
<details>
<summary>Accounts and memberships</summary>

## v1.0.0: current behavior

Users is the primary account manager. One account can have multiple inbound memberships with shared period quota and expiry; each membership retains its own access switch. Groups provide reusable assignment. Distinct accounts sharing a Sub ID remain distinct accounts. Renew and traffic reset project every authorized membership without recreating credentials.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/account.go](web/service/account.go) ·
[web/service/accountlist.go](web/service/accountlist.go) ·
[web/service/accountproject.go](web/service/accountproject.go) ·
[accounts-upgrade-guide.md](#guide-accounts-upgrade-guide-md)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/multi-inbound-client-plan.md).

</details>

<a id="guide-openconnect-plan-md"></a>
<details>
<summary>OpenConnect</summary>

## v1.0.0: current behavior

Install ocserv through Cores, configure the inbound certificate/endpoint and use the client account credentials. Embedded RADIUS supplies supported authentication/accounting; it is not an external daemon installation. Host tun/network privileges and reachable VPN ports are required. Check both runtime logs and measured upload/download for the deployed client mode.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/openconnect.go](web/service/openconnect.go) ·
[web/service/radius.go](web/service/radius.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/openconnect-plan.md).

</details>

<a id="guide-openconnect-remaining-bugs-md"></a>
<details>
<summary>OpenConnect diagnosis reference</summary>

## v1.0.0: current behavior

The diagnosis below records an earlier development state. It is not an outstanding-bugs checklist for v1.0.0. For a current failure, record the current commit, host/kernel, core status, sanitized ocserv/RADIUS logs and a reproducible client attempt. Current installation and node behavior are documented in the linked operational guides.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/openconnect.go](web/service/openconnect.go) ·
[web/service/radius.go](web/service/radius.go) · [test_unit/README.md](#guide-test-unit-readme-md)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/openconnect-remaining-bugs.md).

</details>

<a id="guide-redesign-plan-md"></a>
<details>
<summary>Current interface</summary>

## v1.0.0: current behavior

The shipped panel uses shared theme/components, responsive tables and thirteen web languages. Brand-aware titles and controls read the panel brand setting. Language selection is isolated per request, including subscription pages. The graphical Xray editor is shared between central and node configuration. The historical visual proposals below are not a separate theme installation procedure.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/html/inbounds.html](web/html/inbounds.html) ·
[web/assets/css/tokens.css](web/assets/css/tokens.css) ·
[web/assets/css/components.css](web/assets/css/components.css)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/redesign-plan.md).

</details>

<a id="guide-reseller-plan-md"></a>
<details>
<summary>Representative administration</summary>

## v1.0.0: current behavior

New representative accounts use consumption-based limits and scoped roles; migrated/prepaid accounts keep their applicable billing mode. Update and reset permission are separate; Renew requires both and the narrower scope. Lifetime usage is not erased by traffic reset or renewal. Enforced two-factor enrollment permits only account security/logout until complete. Customer enablement does not bypass exhausted representative policy.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/controller/reseller.go](web/controller/reseller.go) ·
[web/controller/representative.go](web/controller/representative.go) ·
[web/service/accountowner.go](web/service/accountowner.go) ·
[database/model/pasarguard.go](database/model/pasarguard.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/reseller-plan.md).

</details>

<a id="guide-speed-limit-plan-md"></a>
<details>
<summary>Speed and reset behavior</summary>

## v1.0.0: current behavior

Client overrides inherit when empty; zero means unlimited per direction. Storage uses 1024-byte KB/s; MB/s uses 1024-based bytes and Mbps uses decimal bits. Therefore 3 MB/s = 24 Mib/s, approximately 25.17 Mbps. Shared account pacing spans memberships; threshold changes use current-period usage, including central node snapshots. Traffic reset clears current usage without extending expiry or enabling deliberately disabled accounts. Renew additionally restarts the recorded package duration and enables the account; lifetime and node cursors remain.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/speedlimit.go](web/service/speedlimit.go) ·
`third_party/Xray-core/common/speedlimit/speedlimit.go`
· `third_party/Xray-core/common/speedlimit/io.go`

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/speed-limit-plan.md).

</details>

<a id="guide-ssh-plan-md"></a>
<details>
<summary>Built-in SSH proxy</summary>

## v1.0.0: current behavior

This is an embedded account-authenticated forwarding service, not a root shell or a system OpenSSH account manager. Preserve its host key on updates. Export the advertised external endpoint consistently and configure UDP gateway support when required by the client. Outbound SSH host-key pinning accepts the configured fingerprint; a mismatch must fail rather than silently trust a new key.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/ssh_server.go](web/service/ssh_server.go) ·
[web/service/ssh_socks.go](web/service/ssh_socks.go) ·
[web/service/sshoutbound.go](web/service/sshoutbound.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/ssh-plan.md).

</details>

<a id="guide-sstp-plan-md"></a>
<details>
<summary>SSTP</summary>

## v1.0.0: current behavior

SSTP uses its portable backend, TLS material and account authentication/accounting. Install its core, configure reachable endpoints and verify the certificate from the client. Listener availability is distinct from a successful PPP/VPN connection. Host PPP/network prerequisites remain necessary. Location inbounds use the same central account quota and permissions.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/sstp.go](web/service/sstp.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/sstp-plan.md).

</details>

<a id="guide-table-md"></a>
<details>
<summary>Distribution and architecture reference</summary>

**First stable release: v1.0.0.** This table describes deployment targets and architecture support, not a completed live test matrix. Ubuntu 24.04 and Debian 12/13 are recommended targets. Kernel VPN functionality also depends on the VPS kernel, modules, headers, privileges and reachable repositories. The release builds Linux amd64 and arm64 natively; the panel compatibility executable name is unchanged on ARM64. See [installation](README.md) and [test scope](#guide-test-unit-readme-md).

The published release binary is **Linux amd64 / arm64** and requires a running **systemd** system and root
access. Ubuntu 24.04 and Debian 12/13 are recommended. The table lists upstream target
distributions, not a full test certification of this fork.

| Distribution            | Upstream targets |
| ----------------------- | ---------------- |
| Ubuntu                  | 24.04, 26.04     |
| Debian                  | 12, 13           |
| Fedora                  | 43, 44           |
| AlmaLinux / Rocky Linux | 9, 10            |
| CentOS Stream           | 9, 10            |
| Arch Linux              | Rolling          |

Ubuntu 22.04 is not officially supported upstream. Kernel modules and protocol packages vary between
distributions and kernel flavors; installing the panel is not proof that every VPN backend works on
that host.

The optional apt step in [the offline installer](install-offline.sh) applies to apt-based
distributions. Other distributions use their own package managers. [Installation guide](README.md) ·
[Offline prerequisites](#guide-docs-offline-install-md) · [VM test harness](#guide-test-unit-readme-md).

</details>

<a id="guide-telegram-bot-readme-sales-bot-md"></a>
<details>
<summary>Telegram sales bot: installation and administration</summary>

This guide covers the **standalone VPN-UI sales bot**, not the panel's built-in management bot. The sales bot's current interface is Persian. [راهنمای فارسی](#guide-telegram-bot-readme-sales-bot-md) · [API integration](api-reference.md#representative-and-bot-integration) · [Panel migration](#guide-docs-bot-location-migration-fa-md)

## 1. Requirements

Use Ubuntu or Debian with systemd, root or sudo, x86-64 or ARM64, and network access to Telegram and the panel. The installer downloads prerequisites and a dedicated Node.js runtime. Obtain a BotFather token and the **numeric Telegram ID** of the main bot administrator, not an `@username`. That administrator must open the bot in a private chat and send `/start`.

Have a VPN-UI administrator or representative account with access to the necessary groups, the full panel URL including port and base path, and each panel's subscription base URL. Importing traffic during migration requires a main administrator account on the destination panel. The current sales bot cannot automatically log in to an account with two-factor authentication enabled. HTTP and HTTPS are supported; HTTPS protects credentials in transit.

Fresh installation creates an empty local database; it does not import existing Cloudflare services, orders or wallets. If a previous database or configuration exists, fresh installation stops rather than replacing it. Protect the bot token, panel credentials, subscription links and backups.

## 2. Install and set up your first sale

Run on the server:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/scripts/install-telegram-bot.sh -o install-telegram-bot.sh && sudo bash install-telegram-bot.sh
```

1. Choose **1, fresh install**, and enter the BotFather token and numeric administrator ID. The installer creates and starts `vpn-ui-telegram-bot`.
2. Send `/start` to the bot in Telegram and open the administration panel, or send `/admin`.
3. Under **bot settings**, choose the panel connection option and enter the complete panel URL, username, password and subscription base URL. Use the separate add-panel option for additional panels.
4. Check connectivity and groups using the panel connection check. Under **category management**, create a category bound to one group on one panel. A group may contain multiple inbounds.
5. Under **plan management**, create a plan with category, traffic allowance, duration and price. Configure card and support details. Verify purchase and renewal with a test account and payment before selling.

Only one bot instance should receive updates for a token. If another instance uses a webhook, server menu option 7 removes the webhook after `YES` confirmation and disconnects that instance; pending updates are retained.

## 3. Server management menu

After installation open the menu from any directory:

```bash
sudo vpn-ui-bot
```

| Option | Purpose |
| --- | --- |
| 1 | Fresh install; stops if previous configuration or database exists. |
| 2 | Service status. |
| 3, 4, 5 | Start, stop and restart the bot. |
| 6 | Show the last 100 log lines. |
| 7 | Move from webhook to server polling, with confirmation. |
| 8 | Create a local bot database backup and show its path. |
| 9 | Download the current main-branch bot, back up and update it. Existing data is preserved; an unrecognized database schema change stops the update. |
| 10 | Uninstall the program. Permanently deleting configuration, database and backups requires a separate `DELETE` confirmation. |
| 11 | Counts in the **bot** database, not the total number of panel users. |
| 12 | Restore a bot database backup from its full path after `RESTORE` confirmation. |
| 13 | Enable or change the automatic Telegram backup interval, disable it, inspect its status or send a test backup; intervals use minutes or hours. |
| 0 | Exit the menu. |

If an older menu fails to update because a runtime module was omitted, run the current updater directly once. The current updater stages runtime files and checks entry-point imports before stopping the service; if a module is missing, preparation fails while the existing service remains running:

```bash
curl -fsSL https://raw.githubusercontent.com/admin6501/vpn-ui/main/telegram-bot/manage-server.sh -o /tmp/vpn-ui-bot-update.sh && sudo bash /tmp/vpn-ui-bot-update.sh --update
```

Local snapshots are stored in `/var/lib/vpn-ui-bot/backups`. These are bot database backups, not panel backups. Restore validates the file and backs up the current bot database before replacing it; reconcile pending orders and services with the panel afterwards. Current configuration and token remain; a changed token may require panel credentials to be configured again. Automatic backups go only to the main administrator IDs recorded at installation; each must first send `/start`.

## 4. Customer menu

- **My services:** View each service's live status and subscription link, list individual configurations and request their text or QR, open the subscription page and renew. Configuration availability depends on the subscription output and panel. Customers may confirm deletion of a service, which also deletes it from the panel. Only bot administrators can toggle individual configurations.
- **Buy:** Choose a category, plan and custom or random service name, then pay by wallet or card transfer. A duplicate custom name is rejected and another is required.
- **Wallet:** View balance and history and request a top-up within configured limits. A card-receipt top-up is credited after administrator approval.
- **Trial:** When enabled, the categories selected by the administrator are listed with their panel names; the customer chooses one and then a custom or random name. Each user gets one trial in total, not one per panel.
- **My referral code / enter referral code:** Obtain or register an invitation code according to the administrator's settings. The inviter's reward is a discount on the next purchase, not a wallet deposit.
- **Download apps / support:** View configured applications and download links or contact support.
- **Change location:** When enabled by the administrator, the customer can choose a destination for their service. The new subscription link appears in that service after migration.

## 5. Telegram administrator menu

Open `/admin` or the administrator button:

| Option | Purpose |
| --- | --- |
| Bot settings | Panel connections, trial, card, support, channel, start text, menu image, wallet limits, alerts, automatic deletion and location changes; see the next section. |
| Plan management | Add, change price, traffic, duration and category, or delete a plan. Customers choose category before plan. |
| Category management | Create, rebind or delete categories and select a group on a panel. Identically named groups on different panels are distinct. |
| Administrators | List administrators; only the main administrator can add or remove additional administrators. |
| Sales statistics | View statistics recorded by the bot. |
| User list | Ten users per page; view services, all orders and wallet history, adjust balance, send a private message and block/unblock bot access. Blocking the bot does not disable VPN service. |
| Service search | Search bot-registered service or panel account names, view status, manage configurations and confirm deletion from both bot and panel. The bot ID is the service's internal database number. |
| Broadcast / message status | Preview and confirm text, photo, voice/audio or forwarded broadcasts; inspect sent, failed and uncertain results. Blocked users are excluded and uncertain delivery is not automatically repeated. Private messages from the user page are text. |
| Wallet management / orders needing review | Review and adjust balances with a ledger; the user receives an adjustment notification. Refunded payments with uncertain outcomes remain available for review. |
| Referral reward | Set the inviter's next-purchase discount in toman; zero disables it. |
| Discount codes | Create percentage or fixed codes with total, per-user and day limits; zero for a limit means unlimited. Disable or delete codes as needed. |
| App management | Add, edit, enable, disable or remove an application and its download links. |
| Allow trial again / reset all trials | Re-enable a single user's trial or, after confirmation, reset completed trial eligibility for everyone. Existing services are not deleted and uncertain requests remain protected. |
| Check panel connection | Test connectivity and show accessible groups/inbounds. |
| Customer menu | Return to the customer view. |

Commands are also available: `/settings`, `/set KEY VALUE`, `/plans`, `/setprice KEY PRICE`, `/setplan KEY PRICE GB`, `/delplan KEY`, `/stats`, `/admins`, `/addadmin ID`, `/deladmin ID`, `/resettest ID` and `/panelcheck`. Use the button menu to create a plan and set its category and duration.

## 6. Settings and payments

- **Connected panels:** The main bot administrator can view status/groups and edit the name, address, username, password and subscription base for each panel. Changing its name only changes its display label; it does not transfer the connection or services. A panel with a registered service or pending order cannot be removed. Changing a category's group or panel URL alone does not transfer existing services.
- **Trial:** Enable/disable it and set its traffic in MB, duration in days and select or clear one or more trial categories. The previous single selection is retained after update.
- **Card and support:** Set the card number, cardholder and support ID. After choosing card transfer, the customer sees amount and card details and sends a photo receipt for administrator review. Wallet is a separate payment method.
- **Minimum and maximum wallet top-up:** Set in toman; a maximum of zero means no configured maximum.
- **Required channel membership:** First add the bot to the channel as an administrator, then set the channel username or ID and invite link.
- **Start text and menu image:** `{name}` inserts the user's name. Send `-` to restore the default start text or clear the image URL.
- **Subscription alerts:** Enable/disable and configure days and GB remaining. Zero disables the respective threshold; no alert is sent for an unlimited dimension. The server checks approximately every five minutes, up to 500 panel accounts per pass.
- **Automatic expired-service deletion:** Disabled by default. Set days after expiry; zero means no additional grace period. Only registered services with a real expiry are considered; exhausted traffic alone is insufficient. A pending review or uncertain identity blocks deletion.
- **Customer location change:** Enable or disable customer-initiated migration.

Referral discount is applied first, then a coupon applies to the remaining price. Coupon capacity is reserved during checkout and released on cancellation or incomplete payment according to its deadline; a receipt awaiting review can hold it until resolved. Rejecting a receipt does not automatically refund a bank transfer.

## 7. Renewal and migration

Bot renewal offers plans in the service's category and **edits the existing client**. Existing usage remains; the purchased traffic and time are added to the remaining allowance. An expired deadline starts from renewal time; unlimited quota or time stays unlimited. The panel's own renewal button has different reset semantics. Representative renewals and identities containing `/` require a panel with the guarded edit capability; representative credit and duration policies still apply. Coordinate simultaneous edits made directly in the panel and bot.

For migration connect both panels and create a destination category bound to its group. From **connected panels → bulk service migration**, the administrator can choose one, several or all services of the source panel. When enabled, a customer can migrate their own service. Only services registered in the bot are moved. The destination requires the traffic-import API and a main administrator account; after destination verification, the source service is deleted. Source usage not yet recorded can be missed. Rebinding a category alone does not move services.

When a create, renewal, delete or migration response is uncertain, reconcile the order and service in the bot and panel before retrying; blind retries can apply an operation twice. When a wallet payment has an uncertain panel result, the amount returns to the wallet and the order is held for review. Check both panels before releasing a migration review lock.

## 8. Troubleshooting and files

```bash
sudo systemctl status vpn-ui-telegram-bot --no-pager -l
sudo journalctl -u vpn-ui-telegram-bot -n 100 --no-pager
```

If the bot does not respond, check service status, Telegram connectivity and any webhook used by another instance. If panel connection fails, verify the full URL/base path, credentials, group permissions and the 2FA limitation. “Service not found” can mean the saved identity was not found in the connected panel; also check connectivity. For uncertain payments or operations, reconcile the order, wallet and both sides before retrying.

Application files are under `/opt/vpn-ui-telegram-bot`, configuration under `/etc/vpn-ui-bot`, and the database and backups under `/var/lib/vpn-ui-bot`. Changing the bot token can require encrypted panel connections to be configured again.

</details>

<a id="guide-test-unit-readme-md"></a>
<details>
<summary>vpn-ui test unit</summary>

## First stable release verification

The [release workflow](.github/workflows/release.yml) builds amd64 and arm64 natively and runs accounting, renewal/permission, node data-path, TLS, offline installer/update and browser regressions. Translation checks render every catalog message, preserve variables/configuration literals, resolve regional dialects and exercise concurrent panel/subscription languages. Mocked Telegram commands run locally; they do not send real chat messages. Browser checks cover all thirteen supported locales.

`node test_unit/inbound_create_roster_test.cjs` checks the real model/form handlers for empty
new listeners across protocols and Shadowsocks ciphers. `TestGroupsFreshInboundAndDeleteRecreatePreserveAccount`
uses real controller/database operations for group-free creation and replacement without credential/usage loss.
`TestInboundCreateGroupsBrowserRuntime` runs the same lifecycle with actual cipher selection in modern/legacy
forms, in English and Persian; enable it with `RUN_NODE_UI_BROWSER=1`.

Documentation/link coverage is checked by `python3 test_unit/documentation_test.py`; browser language selection by `node test_unit/language_selection_test.cjs`. The Incus matrix below is a separate privileged live-protocol harness, not evidence that all entries ran in CI. Do not substitute dated results for a current deployment test.

Automated end-to-end test harness for the vpn-ui panel across a matrix of Linux distros, driven over
the panel's real HTTP API and exercised with live VPN clients. Backend: **incus VMs**, **Python**,
**bash**.

> This is the upstream Incus harness, not a report that all distributions/protocols passed for this
> fork. It needs internet and privileged VM infrastructure; it is not an offline installation tool.
> For a release binary, copy `vpn-ui-amd64` to `test_subject/vpn-ui` and make it executable.

## What it tests

Per server distro (own isolated incus bridge, run in parallel):

1. **core-init** — push binary, start panel, run panel-driven provisioning (kernel modules +
   packages + daemons), reboot if required, assert every step ok/warn, modules loaded, cores not in
   error.
2. **server-setup** — create one inbound each for **openvpn / l2tp / pptp** (2 accounts each,
   `clientToClient` + `crossInbound` enabled), add the external **outbound** (non-default, parsed
   from a user-supplied Xray share link — vless/vmess/ss/trojan) and an email-based routing rule for
   `route_domain`, then assert the panel auto-translated `user`→`source-IP`.
3. **per protocol** (openvpn, l2tp, pptp), using 2 Ubuntu-26 client VMs:
   - **connect variants**
     - openvpn: tcp & udp × new & old cipher (server `cipherMode=all`)
     - l2tp: raw & ipsec (PSK)
     - pptp: single
   - **dns-resolve** (per connect variant) — `dig +short` a domain through the tunnel; PASS on an A
     record. Proves tunnel DNS works on every transport/cipher, not just once.
   - **internet** through the tunnel
   - **dns leak** (public bash.ws service; fail if a local-bridge resolver leaks)
   - **xray routing** — `route_domain` exits via the external outbound while `control_domain` uses
     the default; both exit IPs read from Cloudflare's `/cdn-cgi/trace`, a split (routed ≠ direct)
     proves routing. Exit country is not asserted (outbound is user-supplied).
   - **client-to-client** — client A pings client B on the same inbound
   - **cross-inbound** — client A pings a client on the _peer_ protocol's inbound (cross-inbound is
     an IP/inbound-level gate, so cross-protocol exercises it)
4. **awg** (AmneziaWG) - connect, dns-resolve, internet, dns-leak, xray routing, client-to-client
   and per-account usage/termination, the same shape as the `wg-c` phase. AmneziaWG is obfuscated
   WireGuard, so both ends need the out-of-tree `amneziawg` kernel module: the panel DKMS-builds it
   on the server during `core-init`, and this phase DKMS-builds it on the client VM as well
   (idempotent, a fast no-op once present) before it dials the tunnel.
5. **anytls / tuic / naive** - the Xray-**native** protocols. Everything above is served by a
   bundled daemon or an in-binary Go server with xray only downstream of it; here xray _is_ the
   server, so account matching, per-user stats and the limiter all run on the core's own path. The
   client is xray as well: the harness lifts the **server's live core** onto the client VM (the
   panel overwrites `bin/xray-linux-amd64` from its embedded copy on every start, so the file in
   `test_subject/bin/` can easily predate the protocol), runs it with a local socks inbound plus the
   matching outbound, and puts `badvpn-tun2socks` on `tun0` in front of it, the same system-tunnel
   trick `clients/ssh.py` uses. So they run the full shared suite (connect, dns-resolve,
   tunnel-egress, internet, dns-leak, routing, multi-inbound, usage, multiplier, termination)
   **minus** client-to-client and cross-inbound, which need a client tunnel address that a proxy
   never hands out. `routing` is the sharpest per-client proof in the harness for these: xray puts
   the matched account on the session, so the panel's `user` rules split A (freedom) from B
   (blackhole) with no source-IP translation at all. Per protocol, UDP is where each is most likely
   to be quietly broken, so it is asserted separately:
   - **tuic** - both relay carriers (`udpRelayMode` `native` = one QUIC datagram per packet, `quic`
     = UDP over a QUIC stream), dialed separately against one inbound
   - **anytls** - has no UDP transport; UDP is wrapped in the TLS stream (UoT), and DNS is
     deliberately _not_ routed around it so the check is real
   - **naive** - HTTP CONNECT, proxies no UDP at all: its UDP subtests are N/A with that reason, and
     DNS goes over TCP through the proxy (what a real naive deployment must do) rather than leaking
     to the physical route

### Routing test note

The panel auto-translates a routing rule authored by client **email** (`user:[…]`) into a per-client
**source-IP** rule (dokodemo-door carries no per-user identity; each account gets a deterministic
tunnel IP fed to Xray via tproxy+nftables). So the rule is authored by email exactly per spec, and
the harness both asserts the translation (`getConfigJson`) and proves it live.

## Requirements

- **root** (VM launch + provisioning need it)
- a supported host package manager — **apt / dnf / yum / pacman**
- image remotes reachable (`images:`); a missing distro image is **skipped**, not fatal
- outbound internet from the host/VMs (package installs, external outbound, leak service)
- host resources for `concurrency × 3` VMs (1 server + 2 clients per job)

The backend itself — **incus** (installed + `incus admin init`) and **python3 + requests** (the TOML
config is read with the stdlib `tomllib`) — is bootstrapped for you: on every start `run.sh` checks
it and installs/inits anything missing via `setup.sh` before running (see
[Backend setup](#backend-setup)). On a ready host this check is a no-op.

### Firewall

Each test job runs on its own managed incus bridge, which the host firewall must let through. The
harness opens each bridge in whatever firewall is active:

- **firewalld** — bridge added to the `trusted` zone (no polkit dialog: root, desktop agent
  stripped)
- **ufw** — `ufw route allow` in/out on the bridge + input for DHCP/DNS
- **plain nftables / iptables** (or no firewall) — nothing to do; incus manages its own bridge rules

## Backend setup

`run.sh` runs this for you; call it directly only to provision a host ahead of time:

```bash
sudo ./setup.sh          # install + init incus, python3, deps (idempotent)
```

`setup.sh` detects the package manager (apt/dnf/yum/pacman) and installs incus (Zabbly upstream repo
fallback on older host distros like Debian 12; EPEL on RHEL-family), python3 + pip and the python
deps, starts the incus daemon, and runs `incus admin init --minimal` if no storage pool exists.
Re-running is safe.

## Usage

```bash
# place the prebuilt amd64 binary named `vpn-ui` (+ its bin/ dir) in test_subject/
sudo ./run.sh                          # full 13-distro matrix (auto-setup if needed)
sudo ./run.sh --only ubuntu-24,arch    # subset
sudo ./run.sh -c /path/to/other.toml
```

Live output: parallel jobs stream to one terminal, each line tagged with its distro **and phase** —
`04:38:29 ubuntu-24 [PPTP]  -> A connect [✓ pass] …` — so interleaved jobs stay readable. An
apt-style **progress bar** stays pinned to the bottom row (finished/total distros + what each
in-flight distro is doing); it disappears when output isn't a TTY.

**Stopping a run** — press **Ctrl+C** once: the harness stops scheduling new distros, in-flight jobs
unwind at the next checkpoint (polling loops bail immediately) and tear down their own VMs +
bridges + firewall entries, then a safety-net sweep removes anything left by deterministic name. A
second Ctrl+C force-sweeps everything and exits now. Either way no VMs are left behind.

Output per run: `results/<timestamp>/`

- `results.json` — machine-readable full results
- `report.html` — interactive matrix (distro × phase); click a row for the per-subtest drilldown
  with full logs
- `<distro>.log` — per-job log file (phase-tagged, ANSI-stripped)

## Config (`config.toml`)

| key                                               | meaning                                                                                                                                   |
| ------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `binary`                                          | path to prebuilt vpn-ui panel binary (amd64, static, embedded daemons); default `test_subject/vpn-ui`, pushed with its sibling `bin/` dir |
| `concurrency`                                     | how many distros to test at once (each = 3 VMs on its own bridge)                                                                         |
| `panel.*`                                         | port / creds / base_path / scheme (defaults match the binary)                                                                             |
| `vless_outbound.link`                             | external outbound as an Xray share link (vless/vmess/ss/trojan); `OUTBOUND_LINK` in run.sh overrides it                                   |
| `vless_outbound.tag`                              | tag forced onto the parsed outbound (routing rule references it)                                                                          |
| `vless_outbound.route_domain` / `.control_domain` | routed-vs-direct domains for the trace split                                                                                              |
| `dns_resolve.domain`                              | domain `dig +short`'d through the tunnel per connect variant                                                                              |
| `servers[]`                                       | distro matrix; set `enabled:false` or use `--only` to trim                                                                                |
| `keep_failed_vms`                                 | keep a failed job's VMs for post-mortem instead of deleting                                                                               |

**Outbound link** — set once at the top of `run.sh` (`OUTBOUND_LINK="vless://…"`) or leave empty to
use `vless_outbound.link` in `config.toml`. Any Xray share link works: `vless://` `vmess://` `ss://`
`trojan://`, over tcp/ws/grpc/h2 with none/tls/reality. Parsed by `harness/xraylink.py`.

## Layout

```
run.sh                     root entrypoint (auto-bootstraps backend, then runs)
setup.sh                   host backend installer (apt/dnf/yum/pacman + incus init)
config.toml                everything tunable
test_subject/              the vpn-ui binary under test + its bin/ (xray + geo)
  vpn-ui                   prebuilt panel binary (amd64, static, embedded daemons)
  bin/                     xray core + geo*.dat + config.json (pushed with binary)
harness/
  orchestrator.py          parallel job pool; per-job VM lifecycle + phase-tagged logger
  console.py               bottom-pinned apt-style progress bar + serialized log output
  abort.py                 global Ctrl+C flag; polling loops + phase boundaries check it
  incus.py                 incus CLI wrapper (net + VM, exec/push)
  panel.py                 panel HTTP client (form-encoded, cookie session)
  provision.py             core-init phase
  server_setup.py          inbounds + accounts + outbound + routing
  protocols.py             per-protocol test driver (+ per-variant dns-resolve)
  checks.py                dns-resolve / internet / dns-leak / xray-route / peer-ping
  xraylink.py              parse vless/vmess/ss/trojan share link -> Xray outbound
  probes.py                one-time preflight (external outbound reachability)
  clients/{base,openvpn,l2tp,pptp,openconnect,sstp,ikev2,wgc,awg,mtproto,ssh}.py
                           client VM tooling + connect scripts
  clients/xraytun.py       shared system tunnel for the Xray-native protocols (lifts
                           the server's core to the client, socks + tun2socks on tun0)
  clients/{anytls,tuic,naive}.py
                           their per-protocol outbound + UDP behaviour
  model.py                 result model (JobResult/Phase/SubTest/Status)
report/report.py           results.json + self-contained report.html
```

## Status semantics

`pass` · `fail` (product issue) · `error` (harness/infra) · `skip` (prereq failed / not run) · `na`
(external dependency unavailable, e.g. VLESS down). A distro is "fully passed" only when every phase
is pass.

## Known client-side caveats (tune on real hardware)

- **l2tp/ipsec** uses strongswan's legacy `ipsec.conf` starter (`strongswan-starter`). If a future
  Ubuntu client drops it, the `connect-ipsec` subtest fails while `connect-raw` still validates
  L2TP.
- Package names in `clients/base.py::CLIENT_PKGS_APT` may drift across Ubuntu releases; install is
  best-effort per-package and only hard-fails if `openvpn` is missing.

## Optional apt helper checks (no VM host required)

```bash
bash test_unit/offline_prerequisites_test.sh
```

Run this command from the repository root. It sources the real installer helper and supplies fake
apt executables. It checks Yes/No/EOF handling, invalid answers, missing kernel packages and apt
update/install failures without downloading or installing packages on the test host. Systemd
install/update/rollback checks run separately in the release workflow.

</details>

<a id="guide-tunnel-carrier-plan-md"></a>
<details>
<summary>Tunnel carriers and routes</summary>

## v1.0.0: current behavior

Carrier/outbound policies route selected traffic through the configured next hop. Keep management and the tunnel own outer endpoint reachable outside a default route through that tunnel. Validate the generated route and endpoint reachability before sending all traffic. Panel payload accounting and whole-interface/tunnel meters can measure different legs and overhead; compare the same direction and interval.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/vpnoutcarrier.go](web/service/vpnoutcarrier.go) ·
[web/service/vpnoutvia.go](web/service/vpnoutvia.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/tunnel-carrier-plan.md).

</details>

<a id="guide-wireguard-plan-md"></a>
<details>
<summary>Kernel WireGuard</summary>

## v1.0.0: current behavior

Kernel WireGuard (wg-c) and native Xray WireGuard are separate implementations. Install the corresponding core and host prerequisites. Device slots use individual keys/configurations and tunnel addresses. Download a separate profile per device; copying one profile does not create a new peer. Stable account slots prevent unrelated deletions from shifting addresses.

Use the [panel guide](#guide-docs-panel-guide-md), [README](README.md), [node guide](#guide-docs-nodes-md) and [renewal reference](#guide-docs-client-renewal-md) for current operation.

**Implementation references:** [web/service/wgc.go](web/service/wgc.go) ·
[web/service/rbridge/rbridge.go](web/service/rbridge/rbridge.go) ·
[web/service/corecatalog.go](web/service/corecatalog.go)

[Historical development record](https://github.com/admin6501/vpn-ui/blob/2822df06fbc30c47d147afbf8066df593151726e/wireguard-plan.md).

</details>

<a id="panel-options"></a>
<details>
<summary>Tham khảo tùy chọn bảng điều khiển</summary>


<a id="panel-template-1"></a>
<details>
<summary>activity.html</summary>

[web/html/activity.html](web/html/activity.html)

Tất cả · Hủy bỏ · Đóng · Tạo · Xóa · Đã tắt · Chỉnh sửa · Không có bộ cân bằng tải nào được thêm. · Đã kích hoạt · Đăng nhập · Đăng xuất · Tên ứng dụng · Tự động xóa nhật ký hoạt động cũ · Lưu lượng đã bị chặn · Đủ điều kiện · Kết nối được định tuyến gần nhất · Chưa có kết nối nào được định tuyến · Chọn thủ công · Tuyến ưu tiên · Được dùng gần đây · Không có thông tin về lựa chọn gần nhất · Không có trạng thái trực tiếp của bộ cân bằng · Người thay đổi · Chủ sở hữu máy khách · Xác nhận thanh toán · Khách hàng đã thanh toán cho thay đổi gần nhất chưa? · Ngày và giờ · Xóa các bản ghi hoạt động phù hợp? · Xóa lịch sử tháng này · Xóa đến ngày (UTC) · URL tải xuống · Sự kiện · Trường đã thay đổi · Đang dùng · Hiện không có kết nối đi nào khả dụng · Làm mới · Ẩn khỏi lịch sử của tôi · Lọc theo tài khoản · 60 mục mới nhất và mọi mục trong 24 giờ qua được bảo vệ. · Hiện thông báo sắp hết dung lượng · Hiển thị thông báo sắp hết hạn · Tháng (UTC) · Tài khoản của tôi · Tiếp · This entry is not hidden · Không có khoản thanh toán nào chờ xác nhận · Hệ điều hành · Đã tăng dung lượng hoặc thời hạn · Khách hàng mới, lượt gia hạn và lần tăng dung lượng hoặc thời hạn vẫn ở trạng thái chờ cho đến khi bạn xác nhận thanh toán. · Nhắc tôi về khoản thanh toán của khách hàng · Nền tảng · Trước · Ghi lại thay đổi của máy khách · Hạn mức còn lại · Hiển thị thông báo gia hạn tự động · Gia hạn tự động · Restore to history · Thời gian lưu giữ (ngày) · Cho phép tài khoản này xem nhật ký đăng nhập và đăng xuất của mình · Thùng rác · Đặt hạn mức lưu lượng và thời hạn mới khi khôi phục khách hàng. · Khách hàng của tôi · Xóa vĩnh viễn · Xóa vĩnh viễn mục này? · Dọn sạch thùng rác · Xóa vĩnh viễn tất cả mục trong phần này? · Quản trị viên và đại lý · Khôi phục · Chưa rõ chủ sở hữu · Email · Hết hạn · Hết hạn (ngày) · Gia hạn · Người dùng · Tổng lưu lượng · Dự phòng · Tải ít nhất · Ping ít nhất · Ngẫu nhiên · Vòng Robin · Số ngày cho mỗi GB · Đầu ra · Chuyển đổi dự phòng · Chuyển đổi dự phòng cổng · Kết nối khẩn cấp · Kết nối đi chính · Kết nối dự phòng theo thứ tự · Lưu · Thành công · Không giới hạn · Cập nhật · Tên người dùng

</details>

<a id="panel-template-2"></a>
<details>
<summary>admins.html</summary>

[web/html/admins.html](web/html/admins.html)

Tất cả · Hủy bỏ · Xác nhận · Tạo · Xóa · Đã tắt · Chỉnh sửa · Đã kích hoạt · Đang tải · Quản trị viên · Không có dữ liệu. · Không có · Chuyển tài khoản này và khách hàng của tài khoản vào thùng rác? Cấu hình, hạn mức và thời hạn sẽ được lưu. · Thêm quản trị viên · Quyền tùy chỉnh · Xóa quản trị viên · Xóa quản trị viên này? Hành động này không thể hoàn tác. · Chỉnh sửa quản trị viên · Biệt danh · Chủ sở hữu bảng điều khiển · Quyền · Chuyển giao điểm vào · Chuyển tất cả điểm vào thuộc quản trị viên này sang một quản trị viên khác. · Gán quản trị viên sang vai trò khác trước khi xóa vai trò này. · Xóa vai trò quản trị viên này? · Tên vai trò · Vai trò quản trị viên · Quản trị viên cấp cao · Tất cả quyền đều được bật. Thao tác được bảo vệ vẫn chỉ dành cho chủ sở hữu. · Xác thực hai yếu tố · Tên người dùng · Nhóm · Trạng thái

</details>

<a id="panel-template-3"></a>
<details>
<summary>client_activity.html</summary>

[web/html/client_activity.html](web/html/client_activity.html)

Hủy bỏ · Đóng · Xóa · Đã tắt · Đã kích hoạt · Không có dữ liệu. · Ngoại tuyến · Trực tuyến · Hoạt động máy khách · Hoạt động kết nối cục bộ trong 30 ngày qua. Bật ghi trong phần cài đặt máy khách. · Thành phố · Số kết nối · Lần đầu quan sát · Lần cuối quan sát · Vị trí theo IP là gần đúng. · Tra cứu IP trực tuyến · Khi bật, các IP công cộng thiếu thông tin vị trí hoặc nhà mạng được gửi đến IPWhois qua HTTPS khi xem chi tiết máy khách. · Tỉnh hoặc khu vực · Chi tiết IP và tên miền · Làm mới · Nhà mạng · Tiếp · Không có hoạt động máy khách để hiển thị · Khoảng thời gian quan sát · Tên miền quan sát được · Địa chỉ IP quan sát được · Trước · Xóa toàn bộ nhật ký hoạt động · Xóa vĩnh viễn mọi nhật ký hoạt động bạn có quyền truy cập, kể cả ngoài phạm vi tìm kiếm hiện tại? · Xóa nhật ký của máy khách này · Xóa vĩnh viễn các nhật ký hoạt động đã chọn của máy khách này? · Từ (UTC) · Đến hết (UTC) · Để trống cả hai ngày để xóa các nhật ký đã chọn ở mọi thời điểm. Khoảng ngày bao gồm cả hai ngày và tính theo thời điểm bắt đầu kết nối. · Ghi hoạt động kết nối · Thời lượng · Thời điểm ngắt · Lịch sử kết nối · Thời điểm kết nối · Tổng lưu lượng · Không rõ thời điểm ngắt · Tự động làm mới · Khoảng thời gian · Chi tiết · Tải xuống · Tải lên · Phút · Giây · Tìm kiếm · Đã xảy ra lỗi

</details>

<a id="panel-template-4"></a>
<details>
<summary>clients.html</summary>

[web/html/clients.html](web/html/clients.html)

Hủy bỏ · Bình luận · Đã sao chép · Sao chép · Xóa · Depleted · Đã tắt · Chỉnh sửa · Đã kích hoạt · Lần online gần nhất · Đang tải · Người dùng · Ngoại tuyến · Trực tuyến · Máy khách đã hết hạn · Chưa rõ chủ sở hữu · Thêm hàng loạt · Thay đổi chủ sở hữu · Mặc định · Bắt đầu ở Lần Đầu · Đóng băng · Đông lạnh · Chủ sở hữu / đại lý · Tài khoản chuyển sang danh sách chủ sở hữu mới. Việc sử dụng trước đó vẫn được tính cho người bán lại trước đó. · Thay đổi chủ tài khoản · Giải phóng · Thông tin tài khoản · Thêm người dùng · Tự động gia hạn · Số lần gia hạn còn lại · ngày sau lần dùng đầu tiên · Người dùng này sẽ bị xóa khỏi mọi đầu vào đang phục vụ họ: · Xóa người dùng · Hàng gọn hơn · Email · Hết hạn · Đầu vào · Tốc độ tải xuống và tải lên (~10 giây) · Không có đầu vào · Tài khoản vẫn giữ thông tin đăng nhập, hạn mức và lịch sử sử dụng, nhưng không có gì phục vụ nó: chỉ kết nối được khi chọn một đầu vào. · mật khẩu · Số giao thức · Tổng lưu lượng · Gia hạn · Áp dụng quyền và số dư đại lý. Gói tính ngày trên GB được mua lại toàn bộ khi gia hạn. · Thời hạn gói (ngày) · Đặt lại tải lên và tải xuống, bắt đầu thời hạn từ bây giờ và bật khách. Giữ hạn mức, kết nối, quyền truy cập và lịch sử tổng. · Chưa lưu thời hạn gốc. Nhập số ngày một lần để dùng cho các lần gia hạn sau. · Hàng thoáng hơn · Tìm theo email, ghi chú hoặc đầu vào · đã chọn · Liên kết chia sẻ · liên kết · dùng chung · Giá trị này bao gồm lưu lượng không được ghi nhận đầu vào nguồn. Phần dùng chung đó đã được tính trong tổng tài khoản. · Sắp xếp · Số ngày còn lại (ít nhất trước) · Tên · Người dùng mới nhất · Người dùng cũ nhất · Phần trăm lưu lượng còn lại (ít nhất trước) · ngày · Đã hết hạn · Không bao giờ · tên người dùng VPN · người dùng · Tổng Lưu Lượng · Tự động làm mới · Khoảng thời gian · Hoạt động hàng loạt · Rõ ràng · Xóa các người dùng đã cạn kiệt · Tất cả máy khách trong bảng điều khiển · Chỉ máy khách của tôi · Xóa các máy khách đã hết hạn trong phạm vi đã chọn? · Kích hoạt · Xuất PDF · Xuất TXT · Thông tin · Đặt lại lưu lượng cho toàn bộ người dùng · Đặt lại lưu lượng · Xác nhận đặt lại lưu lượng? · Gói đăng ký · Mật khẩu · Đặt lại · Không giới hạn

</details>

<a id="panel-template-5"></a>
<details>
<summary>common/client_audit.html</summary>

[web/html/common/client_audit.html](web/html/common/client_audit.html)

Bình luận · Đã tắt · Kích hoạt · Đã kích hoạt · Đầu vào khách hàng · Chủ sở hữu máy khách · Thông tin xác thực · Nhóm · Thời hạn ban đầu · Hạn mức ban đầu · Giới hạn · Hạn mức còn lại · Thời hạn gia hạn · Gia hạn tự động · Mức sử dụng hiện tại đã được đặt lại về 0 · Bắt đầu ở Lần Đầu · Đông lạnh · Email · Tổng Lưu Lượng · Đặt lại · Trạng thái · Đã tải xuống · Hết hạn · Không hết hạn · Tổng hạn mức · Đã tải lên · Không giới hạn · Sử dụng

</details>

<a id="panel-template-6"></a>
<details>
<summary>common/device_lock.html</summary>

[web/html/common/device_lock.html](web/html/common/device_lock.html)

Đăng xuất · Mật khẩu hiện tại · Quên mã PIN? · Bảng điều khiển đã khóa · Đặt lại mã PIN thiết bị · Mở khóa · Mã

</details>

<a id="panel-template-7"></a>
<details>
<summary>common/page.html</summary>

[web/html/common/page.html](web/html/common/page.html)

Đóng · Tải ứng dụng cho gói đăng ký · Trạng thái bộ cân bằng · Lịch sử thay đổi máy khách · Hoạt động máy khách · Máy khách đã hết hạn · Lịch sử đăng nhập và đăng xuất · Khách hàng còn dưới 1 GB · Khách hàng hết hạn trong vòng 1 ngày · Thanh toán chờ xác nhận · Gia hạn tự động · Hoạt động · Thùng rác · Khóa bảng điều khiển

</details>

<a id="panel-template-8"></a>
<details>
<summary>component/aPersianDatepicker.html</summary>

[web/html/component/aPersianDatepicker.html](web/html/component/aPersianDatepicker.html)



`date`

</details>

<a id="panel-template-9"></a>
<details>
<summary>component/aSidebar.html</summary>

[web/html/component/aSidebar.html](web/html/component/aSidebar.html)

Quản trị viên · Người dùng · Thu gọn thanh bên · Cài đặt lõi · Trạng thái hệ thống · Mở rộng thanh bên · Đầu vào khách hàng · Đăng xuất · Điều hướng chính · Đại lý · Cài đặt bảng điều khiển · Cài đặt Xray · Bảo mật tài khoản · Nhóm · Nút và vị trí · Bot Telegram

</details>

<a id="panel-template-10"></a>
<details>
<summary>component/aSubBlock.html</summary>

[web/html/component/aSubBlock.html](web/html/component/aSubBlock.html)

Gói đăng ký

</details>

<a id="panel-template-11"></a>
<details>
<summary>component/aTableSortable.html</summary>

[web/html/component/aTableSortable.html](web/html/component/aTableSortable.html)

Xác nhận · Không có dữ liệu. · Đặt lại

</details>

<a id="panel-template-12"></a>
<details>
<summary>component/aThemeSwitch.html</summary>

[web/html/component/aThemeSwitch.html](web/html/component/aThemeSwitch.html)

Tối · Chủ đề · Siêu tối

</details>

<a id="panel-template-13"></a>
<details>
<summary>component/bulkOpsModal.html</summary>

[web/html/component/bulkOpsModal.html](web/html/component/bulkOpsModal.html)

Đóng · Chọn tất cả · Thêm vào nhóm · Nhóm đích · Thay đổi nhóm áp dụng cho mọi thành viên. Thêm kết nối vào mới vào nhóm trước khi sử dụng. · Chuyển thành viên nhóm · Tất cả người dùng trong nhóm nguồn sẽ được chuyển sang nhóm đích và vẫn giữ tư cách thành viên ở các nhóm khác. · Xóa khỏi nhóm · Nhóm nguồn · Nhóm · Số tiền · Áp dụng · Hoạt động hàng loạt · Tài khoản đã chọn · ngày · ETA · Một tài khoản chỉ có thể ở một lần gửi đến l2tp, pptp hoặc ikev2. Mỗi trong số đó xác thực thông qua một daemon được chia sẻ không đặt tên cho thư đến, vì vậy cái thứ hai sẽ không bao giờ được sử dụng một cách âm thầm. · Thêm ngày · Thêm lưu lượng truy cập · Xóa · Tắt · Bật · Đóng băng · Trừ ngày · Trừ lưu lượng truy cập · Giải phóng · Hoạt động · Bỏ qua các tài khoản bị vô hiệu hóa · Bỏ qua các tài khoản bắt đầu sau lần sử dụng đầu tiên · Bỏ qua tài khoản không giới hạn

</details>

<a id="panel-template-14"></a>
<details>
<summary>component/clientActionIcons.html</summary>

[web/html/component/clientActionIcons.html](web/html/component/clientActionIcons.html)

Hủy bỏ · Xóa · Thông tin thêm · Gỡ khỏi đầu vào này · Tài khoản vẫn hoạt động trên mọi đầu vào khác đang phục vụ nó. · Xuất PDF · Xuất TXT · Cấu hình AmneziaWG · Cài đặt GRE · Cấu hình SSH · Cấu hình WireGuard · Mã QR

</details>

<a id="panel-template-15"></a>
<details>
<summary>component/clientActions.html</summary>

[web/html/component/clientActions.html](web/html/component/clientActions.html)

Hủy bỏ · Xác nhận · Xóa · Ngoại tuyến · Trực tuyến · Đóng băng · Giải phóng · Trực tuyến, trên một trong các inbound Xray của tài khoản này. Xray không cho biết là inbound nào. · Bị ảnh hưởng · Xóa vĩnh viễn (các) tài khoản %INBOUNDS% gửi đến và (các) tài khoản %CLIENTS%? Việc xóa một thư đến sẽ xóa tất cả các tài khoản của nó. Điều này không thể hoàn tác được. · Bulk update applied / skipped · Chọn ít nhất một thư đến. · Hoạt động hàng loạt · Đã bỏ qua · Bạn có chắc chắn muốn xóa toàn bộ người dùng đã cạn kiệt không? · Xóa các người dùng đã cạn kiệt · Xóa người dùng · Bạn có chắc chắn muốn xóa người dùng không? · Chưa chọn tài khoản nào · Được phân phối trên %COUNT% lượt truy cập vào · Một tài khoản chỉ có thể ở một lần gửi đến l2tp, pptp hoặc ikev2. Mỗi trong số đó xác thực thông qua một daemon được chia sẻ không đặt tên cho thư đến, vì vậy cái thứ hai sẽ không bao giờ được sử dụng một cách âm thầm. · Bạn có chắc chắn muốn đặt lại tất cả lưu lượng cho toàn bộ người dùng không? · Đặt lại lưu lượng cho toàn bộ người dùng · Bạn có chắc chắn muốn đặt lại tất cả lưu lượng cho các người dùng của điểm vào này không? · Đặt lại lưu lượng cho toàn bộ người dùng của điểm vào · Đặt lại lưu lượng · Xác nhận đặt lại lưu lượng? · Xuất không thành công · Khả dụng · Cac tai khoan se duoc xu ly · Khong du luu luong cho toan bo lo. Ban thieu · Mã QR · Đặt lại

</details>

<a id="panel-template-16"></a>
<details>
<summary>component/trusted_devices.html</summary>

[web/html/component/trusted_devices.html](web/html/component/trusted_devices.html)

Đã lưu cấu hình · Mật khẩu hiện tại · Lưu · Quản trị viên · Cho phép tắt khóa tự động · Áp dụng thời hạn cho thiết bị hiện có · Tự khóa khi không hoạt động · Đổi mã PIN thiết bị · Xác nhận mã PIN · Thiết bị này · Số ngày còn lại · Bật thiết bị tin cậy · Tin cậy thiết bị này · Thiết bị này đã được tin cậy và cài đặt mã PIN. · Hết hạn · Hết hạn tin cậy · Đăng nhập lần đầu · Hoạt động gần nhất · Thời gian chờ tối đa (giây) · Thời gian chờ tối thiểu (giây) · Phút · Tắt khóa tự động · Mã PIN hiện tại · Chủ bảng điều khiển · Đại lý · Đặt lại mã PIN thiết bị · Thu hồi tin cậy của thiết bị · Thu hồi tất cả thiết bị của tài khoản này · Đã thu hồi · Tìm theo tên hoặc ID tài khoản · Giây · Thiết bị tin cậy · Thời hạn tin cậy (ngày) · Tin cậy · Tin cậy từ · Mã

</details>

<a id="panel-template-17"></a>
<details>
<summary>core.html</summary>

[web/html/core.html](web/html/core.html)

Hủy bỏ · Đóng · Xác nhận · Tải xuống · Đang tải · Cài đặt lõi · vắng mặt · Thêm lõi · Đã được cài đặt trên máy chủ này. · Các lõi này chưa được cài đặt trên máy chủ này: · Có nhiều lõi hơn · Phần cuối · Tích hợp trong VPN-UI · Kiểm tra tất cả · Tệp này được tạo tự động. Một chỉnh sửa sai sẽ làm lõi dừng lại và mọi khách hàng trên đó mất kết nối. · Tệp · Lõi không khởi động lại được với cấu hình này. · Bảng điều khiển tạo tệp này từ cài đặt của các inbound. Việc lưu một chỉnh sửa sẽ đóng băng tệp: các inbound và khách hàng bạn thêm về sau sẽ không xuất hiện trong tệp, và với những lõi đọc danh sách khách hàng từ chính tệp này thì họ không thể kết nối, cho tới khi bạn đặt lại về mặc định. Bảng điều khiển kiểm tra những gì có thể và khôi phục nội dung cũ nếu lõi không khởi động được, nhưng cấu hình khởi động được rồi hoạt động sai thì nó không phát hiện ra. · Lõi này không có tệp cấu hình. Trạng thái của nó nằm ở netlink của nhân, hoặc chạy ngay bên trong bảng điều khiển. · Lõi này chưa có inbound nào. Hãy thêm một inbound cho lõi này trước, sau đó quay lại để chỉnh sửa cấu hình của nó. · Đã ghi đè · Đặt lại về mặc định · Lưu và áp dụng · Lưu phần ghi đè này, ghi lại tệp và khởi động lại lõi ngay bây giờ? · Trình soạn cấu hình nâng cao · bảng điều khiển thiết lập · WireGuard bị xáo trộn, được xây dựng bằng DKMS · Đường hầm bộ định tuyến với IPsec tùy chọn · IKEv2/IPsec dành cho khách hàng bản địa · Quay số L2TP/IPsec cho khách hàng bản địa · Proxy điện tín MTProto · AnyConnect VPN tương thích với TLS · OpenVPN trên TCP/UDP với cấu hình .ovpn · PPTP kế thừa dành cho khách hàng cũ · Dịch vụ xác thực tích hợp · Cổng SSH được tích hợp trong bảng điều khiển · SSTP trên HTTPS · Hạt nhân WireGuard · Công cụ định tuyến lưu lượng Xray · bị vô hiệu hóa · Chỉnh sửa cấu hình · đã bật · Vẫn được sử dụng bởi (các) %d gửi đến. Xóa chúng đầu tiên. · Ẩn nhật ký bước · Điểm vào · Khởi tạo thiết lập · Đã cài đặt · Chuyển tiếp IP · iproute2 · Mô-đun hạt nhân · Nhân hệ điều hành · Nhật ký · nftables · Chưa có nhật ký nào. · Cài đặt thêm lõi trên máy chủ này. Bất cứ thứ gì đã được cài đặt sẽ tiếp tục chạy mà không bị ảnh hưởng. · Không có gì để hiển thị ở đây. · Đã chọn cài đặt · Chọn lõi VPN mà máy chủ này sẽ chạy. Chỉ những gì bạn chọn mới được cài đặt và bạn có thể thêm hoặc xóa lõi sau này bất kỳ lúc nào. Xray, RADIUS và SSH được tích hợp trong bảng điều khiển và luôn có sẵn. · Chọn lõi để cài đặt · Đã chọn gỡ cài đặt · Loại bỏ lõi khỏi máy chủ này. Các yêu cầu được chia sẻ với lõi mà bạn giữ (ví dụ: IPsec được chia sẻ bởi L2TP và IKEv2) vẫn được giữ nguyên. Không thể xóa lõi có nội dung gửi đến cho đến khi chúng bị xóa. · Gỡ cài đặt lõi · hiện tại · Tải các mô-đun hạt nhân cần thiết và bật chuyển tiếp IP. An toàn để chạy nhiều lần. · Chạy lại thiết lập · Khởi động lại máy chủ ngay bây giờ? Mọi kết nối sẽ bị ngắt trong khoảng một phút khi khởi động lại. · Chi tiết · Xray, OpenVPN, OpenConnect, SSTP và RADIUS không bị ảnh hưởng và tiếp tục chạy. L2TP và PPTP ở chế độ ngoại tuyến cho đến khi bạn khởi động lại. · Sau này · Tải sau khi khởi động lại · Khởi động lại ngay · Gói đã cài đặt · Cần khởi động lại để hoàn tất thiết lập · Hạt nhân này không gửi các mô-đun PPP/L2TP mà L2TP và PPTP cần. Thiết lập đã cài đặt một kernel thực hiện và đặt nó làm mặc định khởi động. Linux chỉ tải các mô-đun hoàn toàn mới từ lần khởi động mới, vì vậy cần phải khởi động lại một lần để hoàn tất. · Máy chủ đang khởi động lại · Bảng điều khiển sẽ không thể truy cập được trong khoảng một phút, sau đó tự động quay lại. Trang này sẽ tự kết nối lại. · Làm mới · Khởi động lại · Chạy thiết lập · Hoàn tất thiết lập · Quá trình thiết lập kết thúc có lỗi; xem lại các bước thất bại · Trước khi lõi VPN có thể chạy, máy chủ cần thiết lập một lần. Việc chạy trên mọi bản phân phối Linux là an toàn và có thể được lặp lại bất kỳ lúc nào. · Phần phụ trợ VPN chưa được thiết lập · Thiết lập phần phụ trợ VPN… · Chia sẻ yêu cầu về máy chủ với · Hiển thị nhật ký bước · Lỗi · Không hoạt động (không có đường vào) · Chưa cài đặt · Đang chạy · Đã dừng · Trích xuất các daemon đi kèm · Kích hoạt chuyển tiếp IP · Thiết lập IPsec (charon) · Tải mô-đun hạt nhân · Dừng lại · Trạng thái và khả năng kiểm soát của mọi lõi phụ trợ · Hệ thống/Cung cấp · Bỏ chọn tất cả · bảng điều khiển gỡ cài đặt · Đã loại bỏ lõi · (các) lõi gửi đến được phục vụ bởi các lõi bạn đang loại bỏ. Chọn phải làm gì với chúng: · Xóa cả nội dung gửi đến · Các thư đến và máy khách của chúng bị xóa cùng với lõi. · Tiếp tục tấn công · Chúng vẫn nằm trong danh sách nhưng ngừng hoạt động cho đến khi lõi được cài đặt lại. · Các lõi này vẫn có hướng vào · Giữ lại, vì lõi bạn vẫn cần nó · Loại bỏ lõi... · Phiên bản · Đã khóa · Nhật ký trực tiếp · Bảng điều khiển này gửi lõi Xray đã được ghim, vá lỗi được gói vào tệp nhị phân. Không được phép thay đổi hoặc cập nhật phiên bản cốt lõi. · Khởi động lại tất cả các lõi

</details>

<a id="panel-template-18"></a>
<details>
<summary>form/client.html</summary>

[web/html/form/client.html](web/html/form/client.html)

Bình luận · Máy chủ · Bắt đầu ở Lần Đầu · Khoảng thời gian · Tự động gia hạn · Tự động gia hạn sau khi hết hạn. (0 = tắt)(đơn vị: ngày) · Bí mật · Proxy bên ngoài · Giới hạn IP · Vô hiệu hóa điểm vào nếu số lượng vượt quá giá trị đã nhập (nhập 0 để vô hiệu hóa giới hạn IP). · Lịch sử IP · Lịch sử đăng nhập IP (trước khi kích hoạt điểm vào sau khi bị vô hiệu hóa bởi giới hạn IP, bạn nên xóa lịch sử). · Xóa Lịch sử · Email · Vui lòng cung cấp một địa chỉ email duy nhất. · Kích hoạt · Ngày hết hạn · Để trống để không bao giờ hết hạn · = Không giới hạn (đơn vị: GB) · Cổng · Đặt lại lưu lượng · Bạn có thể tìm liên kết gói đăng ký của mình trong Chi tiết, cũng như bạn có thể sử dụng cùng tên cho nhiều cấu hình khác nhau · Vui lòng cung cấp ID Trò chuyện Telegram. (sử dụng lệnh '/id' trong bot) hoặc (@userinfobot) · Tổng lưu lượng · Mật khẩu xác thực · trống = địa chỉ động · Bấm Để Nhận IP · Sử dụng địa chỉ chuyển tiếp hoặc CDN trong các liên kết đã xuất của tài khoản này. Điều này thay đổi các liên kết, không phải trình nghe máy chủ. Để lại vô hiệu hóa để sử dụng địa chỉ máy chủ. · nhãn (tùy chọn), ví dụ: văn phòng chi nhánh · Proxy MTProto · Thay đổi tên người dùng sẽ thay đổi thông tin xác thực. · ID trò chuyện Telegram · Cập nhật cấu hình trên mọi thiết bị sau khi thay đổi tên người dùng này. · Địa chỉ IPv4 công cộng của bộ định tuyến khách hàng. Để trống cho địa chỉ động trên đường hầm dùng chung. · Tên người dùng xác thực NaiveProxy tùy chọn. Để trống để sử dụng email tài khoản. Tên người dùng phải là duy nhất trong lần gửi đến này. · Số ngày cho mỗi GB · Tài khoản nhỏ nhất mà đại lý này được phép tạo. · Chọn ngày · Đã hết hạn · Đăng ký · Mật khẩu · Ghi chú · Đặt lại · Bảo vệ · Sử dụng · Tên người dùng

</details>

<a id="panel-template-19"></a>
<details>
<summary>form/inbound.html</summary>

[web/html/form/inbound.html](web/html/form/inbound.html)

Kích hoạt · Listening IP · Chấp nhận · Giới hạn truy cập · Tài khoản · Quảng cáo máy chủ hoặc cổng khác tới máy khách ngoài máy chủ hoặc cổng này đang nghe. · Đã tắt · Proxy bên ngoài · Một tài khoản có thể giữ bao nhiêu thiết bị hoặc địa chỉ ở đây và điều gì xảy ra ở mức giới hạn. · Cách các byte di chuyển, cùng với các tùy chọn ổ cắm và mặt nạ cuối cùng đi kèm với nó. · Danh tính · Cổng IKE (UDP), tiêu chuẩn 500. Khách hàng tùy chỉnh có thể sử dụng một cổng khác; mỗi thư đến có thể sử dụng riêng của mình. · Giới hạn IP · Chiến lược giới hạn IP · Đang nghe · IP khách hàng đồng thời tối đa trên mỗi tài khoản trong lần gửi đến này. 0 = không có giới hạn. Giới hạn IP của chính khách hàng sẽ ghi đè mặc định này. Các thiết bị đằng sau một NAT chia sẻ một IP và được tính là một, do đó, địa chỉ này giới hạn chứ không phải thiết bị. · Hầu hết khách hàng sử dụng cổng 1701 · Hầu hết khách hàng sử dụng cổng 1723 · Đã di chuyển · Cổng NAT-T · Cổng NAT-Traversal (UDP), tiêu chuẩn 4500. Được sử dụng khi phát hiện thấy NAT giữa máy khách và máy chủ. · Mạng · Hàng mới về · Chưa được tạo. Đây là những gì bạn đang gõ. · Cổng · Giao thức · Tùy chọn dành riêng cho · Hạn ngạch và thanh toán · Từ chối · Bảo vệ · Cổng riêng biệt · cài đặt · Đánh hơi · SSTP tạo đường hầm PPP qua TLS; máy khách kết nối qua TLS trên cổng TCP này. Hầu hết khách hàng sử dụng cổng 443 (cổng HTTPS). · Được lưu trữ trên hàng gửi đến và giống nhau trên mọi giao thức. · TCP và UDP là các phương tiện truyền tải khác nhau, vì vậy cả hai đều có thể liên kết cùng một số cổng. Tắt (mặc định): họ chia sẻ một cổng. Bật: cung cấp cho TCP cổng riêng. · Địa chỉ và giải pháp gửi đến này sẽ được chuyển đến tay khách hàng của mình. · Chứng chỉ và bí mật mà giao thức này xác thực. · TLS, THỰC TẾ và chứng chỉ mà đợt gửi đến này mang lại. · Giao vận · Cổng UDP mà giao diện AmneziaWG này sẽ lắng nghe. 51821 là quy ước, nhưng mỗi awg gửi đến đều có giao diện riêng và cần có cổng RIÊNG, vì vậy các lệnh gửi đến bổ sung phải khác nhau. · Cổng UDP mà giao diện WireGuard này sẽ lắng nghe. 51820 là quy ước, nhưng mỗi wg-c gửi đến đều có giao diện riêng và cần có cổng RIÊNG, do đó, các lệnh gửi đến bổ sung phải khác nhau. · Lõi đọc kết nối để định tuyến nó. · Lệnh gửi đến này được gọi là gì và nó lắng nghe ở đâu. · Khi tài khoản đã ở Giới hạn IP và IP khách hàng mới kết nối: từ chối tài khoản mới hoặc chấp nhận tài khoản đó và ngắt kết nối IP cũ nhất của tài khoản đó (tất cả các kết nối của tài khoản đó). Áp dụng cho mọi tài khoản trong lần gửi này. · Ngày hết hạn · Đặt lại lần cuối · Để trống để không bao giờ hết hạn · = Không giới hạn (đơn vị: GB) · Mặc định để trống · Hàng ngày · Hàng giờ · Hàng tháng · Không bao giờ · Hàng tuần · Tự động đặt lại bộ đếm lưu lượng theo khoảng thời gian xác định · Đặt lại lưu lượng · Áp dụng sau · Giới hạn mỗi tài khoản trên inbound này ở một tốc độ cố định. Giới hạn áp dụng cho từng tài khoản: mỗi người dùng có mức riêng ở tốc độ này, không phải hạn mức dùng chung. · Tải xuống · Tốc độ tải xuống cho mỗi tài khoản, đơn vị KB/s. 0 = không giới hạn. · = Giới hạn ngay từ đầu. (đơn vị: GB) · Đặt tốc độ tải xuống và tải lên riêng biệt. Khi tắt, một tốc độ sẽ giới hạn từng chiều riêng rẽ (không phải tổng gộp). · Tách riêng hai chiều · Giới hạn tốc độ · Tải lên · Tốc độ tải lên cho mỗi tài khoản, đơn vị KB/s. 0 = không giới hạn. · Tốc độ · Tốc độ cho mỗi tài khoản, đơn vị KB/s. Giới hạn tải xuống và tải lên riêng biệt, mỗi chiều ở tốc độ này. 0 = không giới hạn. · Tổng lưu lượng · Tính lưu lượng với tỷ lệ cao hơn sau khi người dùng vượt ngưỡng. Lưu lượng dưới ngưỡng được tính bình thường. · = Áp dụng cho toàn bộ lưu lượng. (đơn vị: GB) · Hệ số nhân lưu lượng · Hệ số nhân · Lưu lượng vượt ngưỡng bị trừ vào hạn mức của người dùng gấp bao nhiêu lần. Ví dụ, 2 sẽ tính 10 MB sử dụng thành 20 MB. · Cổng TCP · Cổng UDP · Máy chủ này · Máy chủ/địa điểm · Chọn ngày · Ghi chú

</details>

<a id="panel-template-20"></a>
<details>
<summary>form/inbound_legacy.html</summary>

[web/html/form/inbound_legacy.html](web/html/form/inbound_legacy.html)

Kích hoạt · Listening IP · Chấp nhận · Đã tắt · Cổng IKE (UDP), tiêu chuẩn 500. Khách hàng tùy chỉnh có thể sử dụng một cổng khác; mỗi thư đến có thể sử dụng riêng của mình. · Giới hạn IP · Chiến lược giới hạn IP · IP khách hàng đồng thời tối đa trên mỗi tài khoản trong lần gửi đến này. 0 = không có giới hạn. Giới hạn IP của chính khách hàng sẽ ghi đè mặc định này. Các thiết bị đằng sau một NAT chia sẻ một IP và được tính là một, do đó, địa chỉ này giới hạn chứ không phải thiết bị. · Hầu hết khách hàng sử dụng cổng 1701 · Hầu hết khách hàng sử dụng cổng 1723 · Cổng NAT-T · Cổng NAT-Traversal (UDP), tiêu chuẩn 4500. Được sử dụng khi phát hiện thấy NAT giữa máy khách và máy chủ. · Cổng · Từ chối · Cổng riêng biệt · SSTP tạo đường hầm PPP qua TLS; máy khách kết nối qua TLS trên cổng TCP này. Hầu hết khách hàng sử dụng cổng 443 (cổng HTTPS). · TCP và UDP là các phương tiện truyền tải khác nhau, vì vậy cả hai đều có thể liên kết cùng một số cổng. Tắt (mặc định): họ chia sẻ một cổng. Bật: cung cấp cho TCP cổng riêng. · Cổng UDP mà giao diện AmneziaWG này sẽ lắng nghe. 51821 là quy ước, nhưng mỗi awg gửi đến đều có giao diện riêng và cần có cổng RIÊNG, vì vậy các lệnh gửi đến bổ sung phải khác nhau. · Cổng UDP mà giao diện WireGuard này sẽ lắng nghe. 51820 là quy ước, nhưng mỗi wg-c gửi đến đều có giao diện riêng và cần có cổng RIÊNG, do đó, các lệnh gửi đến bổ sung phải khác nhau. · Khi tài khoản đã ở Giới hạn IP và IP khách hàng mới kết nối: từ chối tài khoản mới hoặc chấp nhận tài khoản đó và ngắt kết nối IP cũ nhất của tài khoản đó (tất cả các kết nối của tài khoản đó). Áp dụng cho mọi tài khoản trong lần gửi này. · Ngày hết hạn · Đặt lại lần cuối · Để trống để không bao giờ hết hạn · = Không giới hạn (đơn vị: GB) · Mặc định để trống · Hàng ngày · Hàng giờ · Hàng tháng · Không bao giờ · Hàng tuần · Tự động đặt lại bộ đếm lưu lượng theo khoảng thời gian xác định · Đặt lại lưu lượng · Áp dụng sau · Giới hạn mỗi tài khoản trên inbound này ở một tốc độ cố định. Giới hạn áp dụng cho từng tài khoản: mỗi người dùng có mức riêng ở tốc độ này, không phải hạn mức dùng chung. · Tải xuống · Tốc độ tải xuống cho mỗi tài khoản, đơn vị KB/s. 0 = không giới hạn. · = Giới hạn ngay từ đầu. (đơn vị: GB) · Đặt tốc độ tải xuống và tải lên riêng biệt. Khi tắt, một tốc độ sẽ giới hạn từng chiều riêng rẽ (không phải tổng gộp). · Tách riêng hai chiều · Giới hạn tốc độ · Tải lên · Tốc độ tải lên cho mỗi tài khoản, đơn vị KB/s. 0 = không giới hạn. · Tốc độ · Tốc độ cho mỗi tài khoản, đơn vị KB/s. Giới hạn tải xuống và tải lên riêng biệt, mỗi chiều ở tốc độ này. 0 = không giới hạn. · Tổng lưu lượng · Tính lưu lượng với tỷ lệ cao hơn sau khi người dùng vượt ngưỡng. Lưu lượng dưới ngưỡng được tính bình thường. · = Áp dụng cho toàn bộ lưu lượng. (đơn vị: GB) · Hệ số nhân lưu lượng · Hệ số nhân · Lưu lượng vượt ngưỡng bị trừ vào hạn mức của người dùng gấp bao nhiêu lần. Ví dụ, 2 sẽ tính 10 MB sử dụng thành 20 MB. · Cổng TCP · Cổng UDP · Máy chủ này · Máy chủ/địa điểm · Chọn ngày · Giao thức · Ghi chú

</details>

<a id="panel-template-21"></a>
<details>
<summary>form/outbound.html</summary>

[web/html/form/outbound.html](web/html/form/outbound.html)

Ngụy trang · Các khách hàng · Mã hóa · Máy chủ · Không có · Email · UUID · Phiên bản · Dòng chảy · Nhịp tim · Tên giao diện · Ngẫu nhiên · TCP không hoạt động (giây) · Khoảng thời gian duy trì TCP (giây) · TCP hết thời gian chờ dữ liệu chưa được xác nhận (mili giây) · Loại · Địa chỉ · Khoảng thời gian · Người dùng · Mạng · Cổng · Khóa công khai · Không dùng header gRPC · Đồng thời tối đa · Kết nối tối đa · hành động · Chiến lược cổng địa chỉ · TUIC yêu cầu ALPN không trống. Sử dụng h3. · Áp dụng cho · Mảng · Mật khẩu xác thực · Thẩm quyền · BBR (Tự động) · dữ liệu nhị phân · Tốc độ tải xuống Brutal · Tốc độ tải lên Brutal · Quy tắc tên miền được phân tách bằng dấu phẩy, ví dụ: tên miền:example.com,đầy đủ:example.com · Đồng thời · Tắc nghẽn · Bảng tùy chỉnh · Hệ số CWND · Gỡ lỗi · Trì hoãn · Độ trễ (ms) · Proxy quay số · Tắt đường dẫn MTU Dis · Đường xuống (MB/s) · Tốc độ tải xuống · Danh sách cấu hình ECH · Nhập dấu vân tay SHA256 (base64) · Bắt buộc dùng Brutal · mảnh vỡ · Tiêu đề tùy chỉnh · Tiêu đề DNS · Tiêu đề DTLS 1.2 · Tiêu đề SRTP · Tiêu đề uTP · Tiêu đề Video WeChat · Tiêu đề WireGuard · Thời kỳ nhịp tim · Khoảng thời gian nhảy · Cổng hợp tác · Thời gian chờ của phiên không hoạt động, tính bằng giây. Để trống trong 30. Giá trị phải vượt quá 5; thư viện phiên thay thế các giá trị nhỏ hơn bằng 30. · Số lượng phiên nhàn rỗi tối thiểu để sẵn sàng sử dụng lại. Mỗi tiêu thụ bộ nhớ và một kết nối. Để trống theo mặc định. · Khoảng thời gian để kiểm tra các phiên không hoạt động, tính bằng giây. Để trống trong 30. Giá trị phải vượt quá 5. Cài đặt máy khách này không cần khớp với máy chủ. · Kiểm tra nhàn rỗi · Hết thời gian chờ · Cửa sổ khởi tạo Conn · Nhận kết nối ban đầu · Nhận luồng ban đầu · Cửa sổ luồng ban đầu · IP bị chặn · Giữ sống · Giữ thời gian sống · Khoảng thời gian duy trì, tính bằng giây. Để trống cho mặc định cốt lõi là 10. · Chiều dài · Cửa sổ Max Conn · Nhận kết nối tối đa · Tối đa mỗi byte bài đăng · Thời gian chờ tối đa không hoạt động · Luồng đến tối đa · Thời gian yêu cầu tối đa · Số giây có thể tái sử dụng tối đa · Số lần tái sử dụng tối đa · Cửa sổ gửi tối đa · Chia tối đa · Nhận luồng tối đa · Cửa sổ luồng tối đa · Nhàn rỗi tối thiểu · Khoảng thời gian tải lên tối thiểu (Ms) · mKCP Bản gốc · mldsa65 Xác minh · Chế độ · Đa chế độ · ALPN phải phù hợp với máy chủ. Sử dụng h3 trừ khi máy chủ được cấu hình khác. Sự không khớp gây ra lỗi bắt tay TLS. · Chế độ gốc sử dụng các gói dữ liệu QUIC cho UDP. Chế độ nhanh mang UDP qua các luồng QUIC đáng tin cậy; mất gói có thể trì hoãn các gói sau. · Không điều chỉnh hạt nhân · Không tái sử dụng · Tiếng ồn · Mật khẩu xáo trộn · Tên người dùng NaiveProxy riêng biệt tùy chọn. Để trống để sử dụng email tài khoản làm tên người dùng HTTP Basic. · Mở phiên mới cho mỗi kết nối thay vì sử dụng lại phiên không hoạt động. Điều này thêm một cái bắt tay và có thể hữu ích khi máy chủ hoặc thiết bị mạng xử lý việc sử dụng lại phiên không chính xác. · Gói · Khoảng đệm tối đa · Khoảng đệm tối thiểu · ngang hàng · Thâm nhập · Ghim khóa máy chủ của máy chủ SSH bằng dấu vân tay SHA256 hoặc MD5 cũ. Để trống để tin cậy khóa được quan sát đầu tiên, khóa này sẽ được ghi lại để ghim sau này. Phím được ghim không khớp sẽ từ chối kết nối. · được ghim Chứng chỉ ngang hàng Sha256 · Thuật toán điều khiển tắc nghẽn QUIC. Máy chủ phải hỗ trợ nó; các thuật toán được chọn có thể khác nhau theo hướng. · Thông số QUIC · Phạm vi Rand · Chuyển hướng · Đã đặt trước · Trình giải quyết · Loại phản hồi · Đánh dấu tuyến đường · Quy tắc · Gửi yêu cầu đầu tiên bằng cách bắt tay TLS để tiết kiệm một chuyến đi khứ hồi. Yêu cầu đầu tiên này có thể được thực hiện lại. Chỉ kích hoạt khi máy chủ hỗ trợ nó. · Chỉ định tên máy chủ · ID ngắn · qtype đơn (ví dụ: 28) hoặc list/range (ví dụ: 1,3,23-24) · chuỗi · Mặt nạ TCP · Tài khoản email trên máy chủ, được sử dụng để tính toán lưu lượng truy cập. Đây cũng là tên người dùng HTTP Basic mặc định. · UDP Hợp · UDP Khoảng thời gian nhảy tối đa · UDP Khoảng thời gian nhảy tối thiểu · Cổng hợp nhất UDP · Mặt nạ UDP · UDP trên TCP · Rơle UDP · Đường lên (MB/s) · Tốc độ tải lên · 0 (chế độ BBR), ví dụ: 100 mbps · 0 = mặc định · xác minh chứng chỉ ngang hàng theo tên · Kết nối trước Vision · Hạt giống Vision · Vận chuyển HTTP máy khách: TCP sử dụng HTTP/2 qua TLS; UDP sử dụng HTTP/3 qua QUIC và yêu cầu UDP hoạt động. Máy chủ phải hỗ trợ các phương tiện vận chuyển đã chọn. Điều này cũng cập nhật cài đặt truyền tải và ALPN. · Công nhân · X-Byte đệm · Đối tượng XHTTP · đồng thời xudp · giữ cái được lưu trữ · Mux · Tên dịch vụ · Chiến lược · Miền · Bị bỏ qua khi proxy trình quay số được đặt: proxy trình quay số được ưu tiên và giao diện không bao giờ bị ràng buộc. · Liên kết · Gửi qua · Địa chỉ máy chủ SSH · Bảo mật · Khóa cá nhân · Ghim khóa máy chủ · Cụm mật khẩu chính · Mật khẩu · Cổng SSH · Trạng thái · Tên người dùng · Thẻ · thẻ duy nhất · Xóa bí mật đã lưu · Nhập từ tệp · Chọn tệp · Thay đổi loại đường hầm sẽ thay thế đường hầm này. Mọi trường phải được nhập lại, bao gồm cả khóa và mật khẩu, vì những trường được lưu trữ thuộc về giao thức trước đó. · Cài đặt lõi mở · Đường đi này đã được ghim vào thiết bị của đường hầm, vì vậy hãy để trống trường này trừ khi bạn cần một địa chỉ nguồn cụ thể. Khi đó nó phải là địa chỉ mà đường hầm chứa; mọi thứ khác, kể cả tên máy chủ, đều bị bỏ qua và đường hầm được sử dụng như cũ. · Trạng thái đường hầm · Các mục được phân tách bằng dấu phẩy · IP được phép · Chiến lược tên miền · Điểm cuối · Khóa chia sẻ · Khoá bí mật · Đường dẫn · Giao thức · Đặt lại · Bảo vệ · Truyền tải

</details>

<a id="panel-template-22"></a>
<details>
<summary>form/protocol/anytls.html</summary>

[web/html/form/protocol/anytls.html](web/html/form/protocol/anytls.html)

Số lượng người dùng · Ngụy trang cho kích thước bản ghi TLS của một vài bản ghi đầu tiên của phiên, đây là phần mà người kiểm duyệt có thể đo mà không cần giải mã bất cứ điều gì. Mỗi dòng là một quy tắc: "stop=N" kết thúc phần đệm sau bản ghi thứ N và "N=min-max" cho biết phạm vi kích thước của bản ghi N được đệm vào (dấu phẩy chia một bản ghi thành nhiều bản ghi). Lược đồ của máy chủ là lược đồ có thẩm quyền, do đó, máy khách kết nối với lược đồ khác sẽ được trao lược đồ này trong quá trình bắt tay. Để trống trừ khi bạn có lý do: mặc định tích hợp là lược đồ mà mọi người khác sử dụng và lược đồ duy nhất chính là dấu vân tay. · Một quy tắc trên mỗi dòng. Trống không phải là "không có khoảng đệm": nó có nghĩa là sơ đồ mặc định được tích hợp sẵn, đây là sơ đồ mà hầu hết các hoạt động triển khai nên tiếp tục. · Sơ đồ đệm · Mật khẩu · Người dùng · Email · AnyTLS yêu cầu mã hóa TLS. Trình nghe văn bản gốc A chỉ thích hợp sau bộ kết thúc TLS đáng tin cậy. Việc đưa nó trực tiếp lên internet sẽ loại bỏ mã hóa và ngụy trang. · Clash và mihomo không xuất kết hợp AnyTLS không được hỗ trợ này. Sử dụng TCP với TLS cho những khách hàng đó. Đăng ký thô vẫn có sẵn cho các khách hàng tương thích. · Thư đến này không thực hiện TLS

</details>

<a id="panel-template-23"></a>
<details>
<summary>form/protocol/awg.html</summary>

[web/html/form/protocol/awg.html](web/html/form/protocol/awg.html)

Máy chủ · Chấp nhận · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo và QR thay vì địa chỉ của máy chủ này. Khách hàng quay số đầu tiên hoạt động. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động. Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Các thông số làm rối mã chuyển đổi dpi. Những thứ này phải khớp với máy khách, cấu hình được tạo và QR được nhúng tự động, vì vậy bạn hiếm khi cần chạm vào chúng. Các tiêu đề ma thuật (H1-H4) được máy chủ tạo ra. · Proxy bên ngoài · Dải IP · Khóa chia sẻ trước · Từ chối · Khóa công khai của máy chủ · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Tùy chọn bảo vệ đối xứng bổ sung. Máy chủ tạo khóa chia sẻ trước cho mỗi tài khoản; không cần chìa khóa thủ công. · Khe cắm thiết bị cho mỗi tài khoản. Mỗi vị trí có khóa, cấu hình và IP đường hầm riêng. Sử dụng cấu hình riêng trên từng thiết bị; sử dụng lại một cấu hình chia sẻ một khe cắm duy nhất. · Số lượng gói tin rác được gửi trước khi bắt tay AmneziaWG. · Dữ liệu rác được thêm vào trước gói bắt tay ban đầu. · Dữ liệu rác được thêm vào trước phản hồi bắt tay. · Tiêu đề do máy chủ tạo cho gói cookie. · Tiêu đề do máy chủ tạo cho lần bắt tay ban đầu. · Tiêu đề do máy chủ tạo cho phản hồi bắt tay. · Tiêu đề do máy chủ tạo cho các gói truyền tải. · Kích thước gói tin rác tối đa, tính bằng byte. · Kích thước gói tin rác tối thiểu, tính bằng byte. · Khóa công khai của máy chủ được tạo tự động khi lưu nội dung gửi đến. · Ghi chú

</details>

<a id="panel-template-24"></a>
<details>
<summary>form/protocol/dokodemo.html</summary>

[web/html/form/protocol/dokodemo.html](web/html/form/protocol/dokodemo.html)

Cổng đích · Mạng · Cổng · Cổng tạo · Địa chỉ mục tiêu · Theo dõi chuyển hướng

</details>

<a id="panel-template-25"></a>
<details>
<summary>form/protocol/gre.html</summary>

[web/html/form/protocol/gre.html](web/html/form/protocol/gre.html)

0 = mặc định hạt nhân · Cho phép các máy khách được kết nối liên lạc với nhau · Cho phép không được mã hóa · Đồng thời chấp nhận GRE được gói trong UDP (FOU), dành cho các thiết bị ngang hàng phía sau NAT không thể vượt qua giao thức 47. CHỈ LINUX VÀ OPENWRT: MikroTik, Cisco và Keenetic không triển khai FOU, đó là lý do tại sao điều này tách biệt với bộ chuyển mạch IPsec thay vì đi kèm với nó. Những người ngang hàng không sử dụng nó sẽ không bị ảnh hưởng. Yêu cầu điền IP công khai của thiết bị ngang hàng vào tài khoản: một thiết bị ngang hàng để trống (động) luôn được cung cấp trên GRE đơn giản, vì lưu lượng được bao bọc UDP không mang theo thông tin gì mà máy chủ có thể tìm hiểu địa chỉ thay đổi từ đó. · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động. Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Cổng FOU · Dải IP · IPsec PSK · Tiếp tục chấp nhận các đường hầm đến KHÔNG CÓ IPsec. Tắt tính năng này để yêu cầu mã hóa: các gói giao thức trần-47 sau đó sẽ bị loại bỏ, do đó mọi bộ định tuyến vẫn được định cấu hình cho GRE đơn giản sẽ ngừng hoạt động. Hãy để nó tiếp tục trong khi di chuyển khách hàng hiện tại sang. · Để ở mức 0 để cho phép hạt nhân chọn, điều này hầu như luôn đúng: giá trị chính xác khác nhau ở mỗi chế độ (1476 đối với GRE đơn giản, ít hơn với FOU hoặc IPsec) và hạt nhân đã biết cái nào áp dụng. GRE không thương lượng MTU, vì vậy hãy đặt nó trên bộ định tuyến nếu bạn ghi đè nó. · TTL bên ngoài của các gói được đóng gói. · bộ định tuyến ngang hàng · đóng gói UDP · Cổng UDP mà trình nghe FOU liên kết. Phải khớp encap-dport trên thiết bị ngang hàng. · Gioi han nguoi dung · Bao bọc đường hầm trong IPsec (chế độ truyền tải ESP) trên daemon strongSwan được chia sẻ của bảng điều khiển. Trên bộ định tuyến, đây là thiết bị ngang hàng IPsec cùng với chính sách dành cho giao thức GRE với đường hầm=no. · Bộ định tuyến ngang hàng được phép cho mỗi tài khoản. Mỗi cái sử dụng một địa chỉ đường hầm. Định cấu hình IP công cộng của từng thiết bị ngang hàng trên tài khoản khách hàng. Zero dự trữ 16 chỗ; tối đa 64. · Khóa chia sẻ trước để xác thực bộ định tuyến. Một khóa được tạo tự động; thay thế nó nếu bạn cần một chìa khóa khác. · FOU (đóng gói UDP) · Khóa chia sẻ trước IPsec · IPsec

</details>

<a id="panel-template-26"></a>
<details>
<summary>form/protocol/http.html</summary>

[web/html/form/protocol/http.html](web/html/form/protocol/http.html)

Cho phép minh bạch · Mật khẩu · Tên người dùng

</details>

<a id="panel-template-27"></a>
<details>
<summary>form/protocol/hysteria.html</summary>

[web/html/form/protocol/hysteria.html](web/html/form/protocol/hysteria.html)

Số lượng người dùng · Xác thực · Người dùng · Email · Phiên bản

</details>

<a id="panel-template-28"></a>
<details>
<summary>form/protocol/ikev2.html</summary>

[web/html/form/protocol/ikev2.html](web/html/form/protocol/ikev2.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Chế độ xác thực · Khối liền kề được quản lý tự động (10.6.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · EAP-MSCHAPv2 (tên người dùng/mật khẩu) · Proxy bên ngoài · Tạo · Tạo chứng chỉ tự ký · Cách khách hàng xác thực. EAP-MSCHAPv2 sử dụng tên người dùng/mật khẩu của mỗi tài khoản. PSK sử dụng một bí mật chung cho mọi người. EAP-TLS yêu cầu chứng chỉ ứng dụng khách cho mỗi thiết bị. · Dải IP · Chứng chỉ lẫn nhau (EAP-TLS) · Đường dẫn · PSK (bí mật chung) · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · tự động phát hiện máy chủ IP · Đường dẫn chứng chỉ · Đường dẫn chính · Địa chỉ máy chủ (SAN) · Chứng chỉ máy chủ · Khóa máy chủ · bí mật chung cho tất cả khách hàng · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Tất cả các thiết bị đều sử dụng cùng một khóa chia sẻ trước. Thư đến này có một tài khoản sở hữu định tuyến, hạn ngạch lưu lượng và giới hạn thiết bị. Chỉnh sửa tài khoản đó một cách bình thường; thiết bị không nhập tên người dùng hoặc mật khẩu riêng biệt. · PSK sử dụng một khóa chung cho mọi thiết bị · Đã hết hạn · Tự ký · Khóa chia sẻ trước · Ghi chú

</details>

<a id="panel-template-29"></a>
<details>
<summary>form/protocol/l2tp.html</summary>

[web/html/form/protocol/l2tp.html](web/html/form/protocol/l2tp.html)

Máy chủ · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép khách hàng kết nối mà không cần mã hóa IPsec (L2TP thô trên cổng 1701) · Cho phép các máy khách được kết nối liên lạc với nhau · Cho phép thô (không có PSK) · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · IPsec PSK · Từ chối · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Để trống để tự động gán một phạm vi. Một phạm vi mới được thêm vào khi phạm vi hiện tại đã đầy. · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · IPsec · Khóa chia sẻ trước · Ghi chú

</details>

<a id="panel-template-30"></a>
<details>
<summary>form/protocol/mtproto.html</summary>

[web/html/form/protocol/mtproto.html](web/html/form/protocol/mtproto.html)

Máy chủ · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào các liên kết tg:// của mọi tài khoản thay vì địa chỉ của máy chủ này. Một tài khoản có bộ Proxy bên ngoài riêng sẽ sử dụng proxy đó thay vì cái này. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Proxy bên ngoài · Cổng · The quang cao chi duoc tinh neu luu luong di qua cac relay trung gian cua Telegram, va duong di do la thuoc tinh cua chinh tien trinh proxy. Khi the con duoc dat, moi tai khoan tren inbound nay deu di ra truc tiep tu may chu nay va cac quy tac dinh tuyen dau ra cua ban khong ap dung cho bat ky tai khoan nao. Telegram suy ra khoa phien proxy trung gian tu IP va cong di ra cua chinh may chu nay, nen dua luu luong do qua Xray se doi cong va lam hong bat tay. Hay xoa The quang cao de dinh tuyen inbound nay qua Xray. · The quang cao tat dinh tuyen Xray cho inbound nay · Che do Classic · Lop van chuyen lam roi ban dau (secret khong co tien to). Duoc ho tro rong rai nhung de bi DPI nhan dang nhat. Tat co nghia la proxy tu choi secret thuan. · Che do Secure (dd) · Che do chen ngau nhien (tien to dd trong secret). Che giau mau do dai goi tin truoc DPI. · Che do FakeTLS (ee) · FakeTLS (tien to ee trong secret): luu luong trong giong mot phien HTTPS thong thuong toi ten mien ben duoi. Day la che do khang kiem duyet tot nhat. · Ten mien FakeTLS · Ten mien ma cac lien ket FakeTLS gia dang, duoc ma hoa vao moi secret ee cua inbound nay. Hay chon mot trang HTTPS co that, truy cap duoc, hop ly va khong bi chan. Thay doi no se lam mat hieu luc cac lien ket ee da phat. · Gioi han nguoi dung · So IP client dong thoi toi da cho moi tai khoan, do chinh proxy ap dung (ket noi vuot muc bi tu choi). Gia tri mac dinh la 10; 0 khong phai la khong gioi han ma cho phep 16. Cac thiet bi dung chung mot IP sau NAT duoc tinh la mot. · Ghi chú

</details>

<a id="panel-template-31"></a>
<details>
<summary>form/protocol/naive.html</summary>

[web/html/form/protocol/naive.html](web/html/form/protocol/naive.html)

Số lượng người dùng · Không tìm thấy 404 · Một thư mục trên máy chủ này, được dùng như một trang tĩnh. Nó cần một tệp index.html hoặc đường dẫn gốc trả về một danh sách thư mục, điều mà không có trang web thực sự nào làm được. Mọi thứ trong thư mục đều có thể đọc được một cách công khai, vì vậy đừng trỏ nó vào bất cứ thứ gì bạn sẽ không xuất bản. · Thư mục · Chuỗi cố định · Lễ hội hóa trang · Mạng · Mật khẩu · Nội dung phản hồi · Trả về nguyên văn cho mọi đường dẫn, vì vậy toàn bộ trang web là một trang. Tốt như một trình giữ chỗ nhanh chóng, yếu như ngụy trang: một máy chủ trả lời mọi URL có byte giống hệt nhau rất dễ bị phát hiện. · Proxy ngược · Tệp tĩnh · TCP,UDP (cả hai) · Trang web chuyển tiếp. Chọn một tên hợp lý cho tên máy chủ của máy chủ này, tải nhanh và không bị chặn ở nơi người dùng của bạn đang ở: mọi yêu cầu chưa được xác thực, bao gồm cả yêu cầu của người kiểm duyệt, đều được tìm nạp trực tiếp từ yêu cầu đó. Các yêu cầu được thực hiện từ máy chủ này, vì vậy địa chỉ của nó là địa chỉ mà trang ngược dòng nhìn thấy. · Loại · URL ngược dòng · Tên người dùng · Những gì khách truy cập không được xác thực nhận được. 404 trả về thông báo Không tìm thấy. Tệp tĩnh phục vụ một thư mục từ đĩa của máy chủ này. Reverse Proxy tìm nạp một trang web thực và chuyển tiếp nó, đây là tùy chọn thuyết phục nhất và là tùy chọn nên chọn nếu bạn có một trang web để trỏ tới. Chuỗi cố định trả về một nội dung đóng hộp cho mỗi đường dẫn. · Người nghe nói phiên bản HTTP nào. TCP phục vụ HTTP/2 trên TLS, đây là thứ mà khách hàng ngây thơ sử dụng theo mặc định và là thứ hòa trộn ở mọi nơi. UDP phục vụ HTTP/3 qua QUIC: nhanh hơn trên đường dẫn bị mất dữ liệu, nhưng một số mạng điều tiết hoặc chặn hoàn toàn UDP/443. Việc phục vụ cả hai cho phép khách hàng tự chọn và quay lại. · Người dùng · Email · NaiveProxy sử dụng xác thực cơ bản HTTP. Mã hóa Base64 không phải là mã hóa. Trình nghe văn bản gốc A chỉ thuộc về bộ kết thúc TLS đáng tin cậy; đưa nó lên internet sẽ tiết lộ mật khẩu tài khoản. · Không có TLS, mọi mật khẩu tài khoản sẽ được gửi rõ ràng

</details>

<a id="panel-template-32"></a>
<details>
<summary>form/protocol/openconnect.html</summary>

[web/html/form/protocol/openconnect.html](web/html/form/protocol/openconnect.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.4.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · Proxy bên ngoài · Tạo chứng chỉ tự ký · Dải IP · Đường dẫn · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · Đường dẫn chứng chỉ · Đường dẫn chính · Chứng chỉ máy chủ · Khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Đã hết hạn · Tự ký · Ghi chú

</details>

<a id="panel-template-33"></a>
<details>
<summary>form/protocol/openvpn.html</summary>

[web/html/form/protocol/openvpn.html](web/html/form/protocol/openvpn.html)

Máy chủ · Chấp nhận · AEAD, hiện đại · Tất cả thiết bị · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · CBC, di sản · Nguồn chứng chỉ · Chứng chỉ · Cấu hình máy khách · Máy khách với máy khách · Nội dung · Nội dung: dán hoặc tạo PEM được lưu trữ trong bảng điều khiển. Đường dẫn tệp: trỏ OpenVPN vào các tệp chứng chỉ hiện có trên máy chủ - không có gì được tạo hoặc ghi. · Vào chéo · Tùy chỉnh · Proxy bên ngoài · Đường dẫn tệp · Tên thân thiện · Tạo CA tự ký · Dải IP · Tên hiển thị cho cấu hình đã nhập trong OpenVPN Connect, được ghi vào .ovpn dưới dạng `setenv FRIENDLY_NAME`. Để trống để bỏ qua nó và ứng dụng sẽ quay lại tên tệp. · Thiết bị mới · Thiết bị cũ · Từ chối · Cấu hình TCP (.ovpn) · Cấu hình UDP (.ovpn) · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Bao bọc kênh điều khiển TLS trong một khóa chia sẻ trước, giúp ẩn thao tác bắt tay khỏi các đầu dò. Tùy chọn: tắt nó đi và không cần chìa khóa. Việc thay đổi điều này khi gửi đến trực tiếp có nghĩa là mọi khách hàng phải nhập lại hồ sơ của mình. · Cổng · Được tạo tự động · Được tạo tự động từ CA · Khối địa chỉ được quản lý tự động. UDP sử dụng 10.2.x và TCP sử dụng phạm vi 10.3.x tương ứng. Khối phát triển khi khách hàng được thêm vào. · Tệp chứng chỉ CA · Khóa CA · Chế độ · Chứng chỉ máy chủ · Tệp chứng chỉ máy chủ · Khóa máy chủ · Tệp khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Tệp khóa TLS-Crypt · Chứng chỉ CA · Khóa tls-crypt · Ghi chú

</details>

<a id="panel-template-34"></a>
<details>
<summary>form/protocol/pptp.html</summary>

[web/html/form/protocol/pptp.html](web/html/form/protocol/pptp.html)

Máy chủ · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · Từ chối · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Để trống để tự động gán một phạm vi. Một phạm vi mới được thêm vào khi phạm vi hiện tại đã đầy. · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Ghi chú

</details>

<a id="panel-template-35"></a>
<details>
<summary>form/protocol/shadowsocks.html</summary>

[web/html/form/protocol/shadowsocks.html](web/html/form/protocol/shadowsocks.html)

Mã hóa · Số lượng người dùng · Mật khẩu · Người dùng · Email · Mạng · Đặt lại

</details>

<a id="panel-template-36"></a>
<details>
<summary>form/protocol/socks.html</summary>

[web/html/form/protocol/socks.html](web/html/form/protocol/socks.html)

Kích hoạt · Mật khẩu · Tên người dùng

</details>

<a id="panel-template-37"></a>
<details>
<summary>form/protocol/ssh.html</summary>

[web/html/form/protocol/ssh.html](web/html/form/protocol/ssh.html)

Máy chủ · Chấp nhận · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo thay vì địa chỉ của máy chủ này. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Proxy bên ngoài · Giới hạn IP · Chiến lược giới hạn IP · Từ chối · Khi tài khoản đã đạt giới hạn IP và IP khách hàng mới kết nối: từ chối tài khoản mới hoặc chấp nhận tài khoản đó và ngắt kết nối IP cũ nhất của tài khoản đó (tất cả các phiên của tài khoản đó). · Cổng · IP nguồn đồng thời tối đa cho mỗi tài khoản: mặc định 10, tối đa 64, không giới hạn. Các thiết bị đằng sau một NAT được tính là một IP. Khi đạt đến giới hạn, hãy từ chối IP mới hoặc trục xuất IP cũ nhất. · Ghi chú

</details>

<a id="panel-template-38"></a>
<details>
<summary>form/protocol/sstp.html</summary>

[web/html/form/protocol/sstp.html](web/html/form/protocol/sstp.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.5.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · Proxy bên ngoài · Tạo chứng chỉ tự ký · Dải IP · Đường dẫn · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · Đường dẫn chứng chỉ · Đường dẫn chính · Chứng chỉ máy chủ · Khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Đã hết hạn · Tự ký · Ghi chú

</details>

<a id="panel-template-39"></a>
<details>
<summary>form/protocol/trojan.html</summary>

[web/html/form/protocol/trojan.html](web/html/form/protocol/trojan.html)

Số lượng người dùng · Mật khẩu · Người dùng · Email · Dự phòng · Đường dẫn

</details>

<a id="panel-template-40"></a>
<details>
<summary>form/protocol/tuic.html</summary>

[web/html/form/protocol/tuic.html](web/html/form/protocol/tuic.html)

Số lượng người dùng · UUID · Bắt tay 0-RTT · Hết thời gian xác thực · Kiểm soát tắc nghẽn · Nhịp tim · Kết nối mới mở có thể không được xác thực trong bao lâu trước khi máy chủ ngắt kết nối đó. Ngắn gọn là tốt: đó là điều ngăn chặn một thiết bị ngang hàng không được xác thực giữ trạng thái QUIC ở trạng thái mở. Chỉ tăng nó nếu các máy khách trên đường dẫn rất chậm bị ngắt kết nối trước khi chúng hoàn tất xác thực. · Khoảng thời gian giữa các gói lưu giữ trên kết nối không hoạt động. Đây là những gì giữ cho bản đồ NAT hoặc tường lửa tồn tại để đường hầm nhàn rỗi không bị chết một cách âm thầm. Thấp hơn thì mạnh hơn so với NAT mạnh mẽ và tốn thêm một chút pin và lưu lượng. · Mật khẩu · Bộ điều khiển tắc nghẽn QUIC cho trình nghe này. BBR thường chiến thắng trên đường dẫn bị mất hoặc đường dài vì nó đi theo băng thông đo được thay vì lùi lại trên mỗi gói bị mất, đây là điều khiến TUIC đáng được sử dụng ngay từ đầu. Cubic là mặc định an toàn, được hiểu rõ và phù hợp với những gì luồng TCP của mạng thực hiện. Reno mới cũ hơn và nhẹ nhàng hơn, chủ yếu hữu ích khi BBR lấn át lưu lượng truy cập khác trên một liên kết nhỏ. · giây · Hết thời gian chờ UDP · Người dùng · Email · Hết thời gian chờ phía máy chủ cho liên kết UDP. Dành đủ thời gian cho trò chơi nhàn rỗi hoặc phiên thoại. · Cho phép khách hàng quay lại gửi yêu cầu đầu tiên với gói mở. Điều này giúp tiết kiệm một chuyến đi khứ hồi nhưng yêu cầu đầu tiên có thể được thực hiện lại. Chỉ kích hoạt nếu khách hàng hỗ trợ nó. · Khách hàng phải đặt ALPN thành h3 · TUIC yêu cầu h3 trong ALPN. Các liên kết được tạo đã bao gồm nó. Khi nhập cấu hình theo cách thủ công, hãy đặt giá trị này để tránh lỗi bắt tay TLS.

</details>

<a id="panel-template-41"></a>
<details>
<summary>form/protocol/tun.html</summary>

[web/html/form/protocol/tun.html](web/html/form/protocol/tun.html)

Tên giao diện · MTU IPv4 · Tự động · Tự động đi · Bảng định tuyến tự động · Máy chủ DNS · Cổng vào · Đơn vị Truyền Tối đa. Kích thước tối đa của các gói dữ liệu. Giá trị mặc định là 1500 · Tên của giao diện TUN. Giá trị mặc định là 'xray0' · Mức Người Dùng · Tất cả các kết nối được thực hiện thông qua inbound này sẽ sử dụng mức người dùng này. Giá trị mặc định là 0

</details>

<a id="panel-template-42"></a>
<details>
<summary>form/protocol/vless.html</summary>

[web/html/form/protocol/vless.html](web/html/form/protocol/vless.html)

Mã hóa · Không có · Số lượng người dùng · Rõ ràng · Dòng chảy · Nhận khóa mới · ML-KEM-768 (Hậu lượng tử) · Ngẫu nhiên · Đặt lại · VLESS trên TLS hoặc REALITY trên phương tiện truyền tải TCP muốn xtls-rprx-vision. Để nó ở chế độ Không cho bất kỳ phương tiện di chuyển nào khác. · X25519 (không phải Hậu lượng tử) · Người dùng · Cài đặt người dùng · Cài đặt giao thức áp dụng cho mọi tài khoản được phục vụ trên đầu vào này. · Email · Dự phòng · Hạt giống Vision · Bảo mật · Đường dẫn

</details>

<a id="panel-template-43"></a>
<details>
<summary>form/protocol/vmess.html</summary>

[web/html/form/protocol/vmess.html](web/html/form/protocol/vmess.html)

Số lượng người dùng · Người dùng · Email · Bảo vệ

</details>

<a id="panel-template-44"></a>
<details>
<summary>form/protocol/wgc.html</summary>

[web/html/form/protocol/wgc.html](web/html/form/protocol/wgc.html)

Máy chủ · Chấp nhận · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo và QR thay vì địa chỉ của máy chủ này. Khách hàng quay số đầu tiên hoạt động. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.7.x). Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · Khóa chia sẻ trước · Từ chối · Khóa công khai của máy chủ · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Tùy chọn bảo vệ đối xứng bổ sung. Máy chủ tạo khóa chia sẻ trước cho mỗi tài khoản; không cần chìa khóa thủ công. · Khe cắm thiết bị cho mỗi tài khoản. Mỗi vị trí có khóa, cấu hình và IP đường hầm riêng. Sử dụng cấu hình riêng trên từng thiết bị; sử dụng lại một cấu hình chia sẻ một khe cắm duy nhất. · Khóa công khai của máy chủ được tạo tự động khi lưu nội dung gửi đến. · Ghi chú

</details>

<a id="panel-template-45"></a>
<details>
<summary>form/protocol/wireguard.html</summary>

[web/html/form/protocol/wireguard.html](web/html/form/protocol/wireguard.html)

Giữ sống · Không điều chỉnh hạt nhân · ngang hàng · IP được phép · Mạng khách · Dải địa chỉ cấp cho đường hầm của khách. Địa chỉ đầu tiên thuộc về chính inbound này, nên một /24 phục vụ 253 thiết bị. · Thiết bị mỗi khách · Mỗi tài khoản nhận bao nhiêu cặp khoá. Hai thiết bị WireGuard không thể dùng chung một cặp. · Xray không báo cáo lưu lượng theo từng peer WireGuard, nên khách trên inbound này không tích luỹ mức dùng: hạn mức không bao giờ hết và không bao giờ hiện trực tuyến. Hạn dùng, công tắc bật và xoá đều hoạt động. · Khóa chia sẻ · Khóa công khai · Khoá bí mật · Đặt lại

</details>

<a id="panel-template-46"></a>
<details>
<summary>form/protocol_legacy/awg.html</summary>

[web/html/form/protocol_legacy/awg.html](web/html/form/protocol_legacy/awg.html)

Máy chủ · Chấp nhận · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo và QR thay vì địa chỉ của máy chủ này. Khách hàng quay số đầu tiên hoạt động. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động. Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Các thông số làm rối mã chuyển đổi dpi. Những thứ này phải khớp với máy khách, cấu hình được tạo và QR được nhúng tự động, vì vậy bạn hiếm khi cần chạm vào chúng. Các tiêu đề ma thuật (H1-H4) được máy chủ tạo ra. · Proxy bên ngoài · Dải IP · Khóa chia sẻ trước · Từ chối · Khóa công khai của máy chủ · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Tùy chọn bảo vệ đối xứng bổ sung. Máy chủ tạo khóa chia sẻ trước cho mỗi tài khoản; không cần chìa khóa thủ công. · Khe cắm thiết bị cho mỗi tài khoản. Mỗi vị trí có khóa, cấu hình và IP đường hầm riêng. Sử dụng cấu hình riêng trên từng thiết bị; sử dụng lại một cấu hình chia sẻ một khe cắm duy nhất. · Số lượng gói tin rác được gửi trước khi bắt tay AmneziaWG. · Dữ liệu rác được thêm vào trước gói bắt tay ban đầu. · Dữ liệu rác được thêm vào trước phản hồi bắt tay. · Tiêu đề do máy chủ tạo cho gói cookie. · Tiêu đề do máy chủ tạo cho lần bắt tay ban đầu. · Tiêu đề do máy chủ tạo cho phản hồi bắt tay. · Tiêu đề do máy chủ tạo cho các gói truyền tải. · Kích thước gói tin rác tối đa, tính bằng byte. · Kích thước gói tin rác tối thiểu, tính bằng byte. · Khóa công khai của máy chủ được tạo tự động khi lưu nội dung gửi đến. · Ghi chú

</details>

<a id="panel-template-47"></a>
<details>
<summary>form/protocol_legacy/gre.html</summary>

[web/html/form/protocol_legacy/gre.html](web/html/form/protocol_legacy/gre.html)

0 = mặc định hạt nhân · Cho phép các máy khách được kết nối liên lạc với nhau · Cho phép không được mã hóa · Đồng thời chấp nhận GRE được gói trong UDP (FOU), dành cho các thiết bị ngang hàng phía sau NAT không thể vượt qua giao thức 47. CHỈ LINUX VÀ OPENWRT: MikroTik, Cisco và Keenetic không triển khai FOU, đó là lý do tại sao điều này tách biệt với bộ chuyển mạch IPsec thay vì đi kèm với nó. Những người ngang hàng không sử dụng nó sẽ không bị ảnh hưởng. Yêu cầu điền IP công khai của thiết bị ngang hàng vào tài khoản: một thiết bị ngang hàng để trống (động) luôn được cung cấp trên GRE đơn giản, vì lưu lượng được bao bọc UDP không mang theo thông tin gì mà máy chủ có thể tìm hiểu địa chỉ thay đổi từ đó. · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động. Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Cổng FOU · Dải IP · IPsec PSK · Tiếp tục chấp nhận các đường hầm đến KHÔNG CÓ IPsec. Tắt tính năng này để yêu cầu mã hóa: các gói giao thức trần-47 sau đó sẽ bị loại bỏ, do đó mọi bộ định tuyến vẫn được định cấu hình cho GRE đơn giản sẽ ngừng hoạt động. Hãy để nó tiếp tục trong khi di chuyển khách hàng hiện tại sang. · Để ở mức 0 để cho phép hạt nhân chọn, điều này hầu như luôn đúng: giá trị chính xác khác nhau ở mỗi chế độ (1476 đối với GRE đơn giản, ít hơn với FOU hoặc IPsec) và hạt nhân đã biết cái nào áp dụng. GRE không thương lượng MTU, vì vậy hãy đặt nó trên bộ định tuyến nếu bạn ghi đè nó. · TTL bên ngoài của các gói được đóng gói. · bộ định tuyến ngang hàng · đóng gói UDP · Cổng UDP mà trình nghe FOU liên kết. Phải khớp encap-dport trên thiết bị ngang hàng. · Gioi han nguoi dung · Bao bọc đường hầm trong IPsec (chế độ truyền tải ESP) trên daemon strongSwan được chia sẻ của bảng điều khiển. Trên bộ định tuyến, đây là thiết bị ngang hàng IPsec cùng với chính sách dành cho giao thức GRE với đường hầm=no. · Bộ định tuyến ngang hàng được phép cho mỗi tài khoản. Mỗi cái sử dụng một địa chỉ đường hầm. Định cấu hình IP công cộng của từng thiết bị ngang hàng trên tài khoản khách hàng. Zero dự trữ 16 chỗ; tối đa 64. · Khóa chia sẻ trước để xác thực bộ định tuyến. Một khóa được tạo tự động; thay thế nó nếu bạn cần một chìa khóa khác. · FOU (đóng gói UDP) · Khóa chia sẻ trước IPsec · IPsec

</details>

<a id="panel-template-48"></a>
<details>
<summary>form/protocol_legacy/ikev2.html</summary>

[web/html/form/protocol_legacy/ikev2.html](web/html/form/protocol_legacy/ikev2.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Chế độ xác thực · Khối liền kề được quản lý tự động (10.6.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · EAP-MSCHAPv2 (tên người dùng/mật khẩu) · Proxy bên ngoài · Tạo · Tạo chứng chỉ tự ký · Cách khách hàng xác thực. EAP-MSCHAPv2 sử dụng tên người dùng/mật khẩu của mỗi tài khoản. PSK sử dụng một bí mật chung cho mọi người. EAP-TLS yêu cầu chứng chỉ ứng dụng khách cho mỗi thiết bị. · Dải IP · Chứng chỉ lẫn nhau (EAP-TLS) · Đường dẫn · PSK (bí mật chung) · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · tự động phát hiện máy chủ IP · Đường dẫn chứng chỉ · Đường dẫn chính · Địa chỉ máy chủ (SAN) · Chứng chỉ máy chủ · Khóa máy chủ · bí mật chung cho tất cả khách hàng · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Tất cả các thiết bị đều sử dụng cùng một khóa chia sẻ trước. Thư đến này có một tài khoản sở hữu định tuyến, hạn ngạch lưu lượng và giới hạn thiết bị. Chỉnh sửa tài khoản đó một cách bình thường; thiết bị không nhập tên người dùng hoặc mật khẩu riêng biệt. · PSK sử dụng một khóa chung cho mọi thiết bị · Đã hết hạn · Tự ký · Khóa chia sẻ trước · Ghi chú

</details>

<a id="panel-template-49"></a>
<details>
<summary>form/protocol_legacy/l2tp.html</summary>

[web/html/form/protocol_legacy/l2tp.html](web/html/form/protocol_legacy/l2tp.html)

Máy chủ · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép khách hàng kết nối mà không cần mã hóa IPsec (L2TP thô trên cổng 1701) · Cho phép các máy khách được kết nối liên lạc với nhau · Cho phép thô (không có PSK) · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · IPsec PSK · Từ chối · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Để trống để tự động gán một phạm vi. Một phạm vi mới được thêm vào khi phạm vi hiện tại đã đầy. · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · IPsec · Khóa chia sẻ trước · Ghi chú

</details>

<a id="panel-template-50"></a>
<details>
<summary>form/protocol_legacy/mtproto.html</summary>

[web/html/form/protocol_legacy/mtproto.html](web/html/form/protocol_legacy/mtproto.html)

Máy chủ · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào các liên kết tg:// của mọi tài khoản thay vì địa chỉ của máy chủ này. Một tài khoản có bộ Proxy bên ngoài riêng sẽ sử dụng proxy đó thay vì cái này. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Proxy bên ngoài · Cổng · The quang cao chi duoc tinh neu luu luong di qua cac relay trung gian cua Telegram, va duong di do la thuoc tinh cua chinh tien trinh proxy. Khi the con duoc dat, moi tai khoan tren inbound nay deu di ra truc tiep tu may chu nay va cac quy tac dinh tuyen dau ra cua ban khong ap dung cho bat ky tai khoan nao. Telegram suy ra khoa phien proxy trung gian tu IP va cong di ra cua chinh may chu nay, nen dua luu luong do qua Xray se doi cong va lam hong bat tay. Hay xoa The quang cao de dinh tuyen inbound nay qua Xray. · The quang cao tat dinh tuyen Xray cho inbound nay · Che do Classic · Lop van chuyen lam roi ban dau (secret khong co tien to). Duoc ho tro rong rai nhung de bi DPI nhan dang nhat. Tat co nghia la proxy tu choi secret thuan. · Che do Secure (dd) · Che do chen ngau nhien (tien to dd trong secret). Che giau mau do dai goi tin truoc DPI. · Che do FakeTLS (ee) · FakeTLS (tien to ee trong secret): luu luong trong giong mot phien HTTPS thong thuong toi ten mien ben duoi. Day la che do khang kiem duyet tot nhat. · Ten mien FakeTLS · Ten mien ma cac lien ket FakeTLS gia dang, duoc ma hoa vao moi secret ee cua inbound nay. Hay chon mot trang HTTPS co that, truy cap duoc, hop ly va khong bi chan. Thay doi no se lam mat hieu luc cac lien ket ee da phat. · Gioi han nguoi dung · So IP client dong thoi toi da cho moi tai khoan, do chinh proxy ap dung (ket noi vuot muc bi tu choi). Gia tri mac dinh la 10; 0 khong phai la khong gioi han ma cho phep 16. Cac thiet bi dung chung mot IP sau NAT duoc tinh la mot. · Ghi chú

</details>

<a id="panel-template-51"></a>
<details>
<summary>form/protocol_legacy/openconnect.html</summary>

[web/html/form/protocol_legacy/openconnect.html](web/html/form/protocol_legacy/openconnect.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.4.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · Proxy bên ngoài · Tạo chứng chỉ tự ký · Dải IP · Đường dẫn · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · Đường dẫn chứng chỉ · Đường dẫn chính · Chứng chỉ máy chủ · Khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Đã hết hạn · Tự ký · Ghi chú

</details>

<a id="panel-template-52"></a>
<details>
<summary>form/protocol_legacy/openvpn.html</summary>

[web/html/form/protocol_legacy/openvpn.html](web/html/form/protocol_legacy/openvpn.html)

Máy chủ · Chấp nhận · Tất cả thiết bị · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Nguồn chứng chỉ · Chứng chỉ · Cấu hình máy khách · Máy khách với máy khách · Nội dung · Nội dung: dán hoặc tạo PEM được lưu trữ trong bảng điều khiển. Đường dẫn tệp: trỏ OpenVPN vào các tệp chứng chỉ hiện có trên máy chủ - không có gì được tạo hoặc ghi. · Vào chéo · Tùy chỉnh · Proxy bên ngoài · Đường dẫn tệp · Tên thân thiện · Tạo CA tự ký · Dải IP · Tên hiển thị cho cấu hình đã nhập trong OpenVPN Connect, được ghi vào .ovpn dưới dạng `setenv FRIENDLY_NAME`. Để trống để bỏ qua nó và ứng dụng sẽ quay lại tên tệp. · Thiết bị mới · Thiết bị cũ · Từ chối · Cấu hình TCP (.ovpn) · Cấu hình UDP (.ovpn) · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Bao bọc kênh điều khiển TLS trong một khóa chia sẻ trước, giúp ẩn thao tác bắt tay khỏi các đầu dò. Tùy chọn: tắt nó đi và không cần chìa khóa. Việc thay đổi điều này khi gửi đến trực tiếp có nghĩa là mọi khách hàng phải nhập lại hồ sơ của mình. · Cổng · AEAD — hiện đại · Được tạo tự động · Được tạo tự động từ CA · Khối địa chỉ được quản lý tự động. UDP sử dụng 10.2.x và TCP sử dụng phạm vi 10.3.x tương ứng. Khối phát triển khi khách hàng được thêm vào. · Tệp chứng chỉ CA · Khóa CA · CBC - di sản · Chế độ · Chứng chỉ máy chủ · Tệp chứng chỉ máy chủ · Khóa máy chủ · Tệp khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Tệp khóa TLS-Crypt · Chứng chỉ CA · Khóa tls-crypt · Ghi chú

</details>

<a id="panel-template-53"></a>
<details>
<summary>form/protocol_legacy/pptp.html</summary>

[web/html/form/protocol_legacy/pptp.html](web/html/form/protocol_legacy/pptp.html)

Máy chủ · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · Từ chối · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Để trống để tự động gán một phạm vi. Một phạm vi mới được thêm vào khi phạm vi hiện tại đã đầy. · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Ghi chú

</details>

<a id="panel-template-54"></a>
<details>
<summary>form/protocol_legacy/ssh.html</summary>

[web/html/form/protocol_legacy/ssh.html](web/html/form/protocol_legacy/ssh.html)

Máy chủ · Chấp nhận · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo thay vì địa chỉ của máy chủ này. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Proxy bên ngoài · Giới hạn IP · Chiến lược giới hạn IP · Từ chối · Khi tài khoản đã đạt giới hạn IP và IP khách hàng mới kết nối: từ chối tài khoản mới hoặc chấp nhận tài khoản đó và ngắt kết nối IP cũ nhất của tài khoản đó (tất cả các phiên của tài khoản đó). · Cổng · IP nguồn đồng thời tối đa cho mỗi tài khoản: mặc định 10, tối đa 64, không giới hạn. Các thiết bị đằng sau một NAT được tính là một IP. Khi đạt đến giới hạn, hãy từ chối IP mới hoặc trục xuất IP cũ nhất. · Ghi chú

</details>

<a id="panel-template-55"></a>
<details>
<summary>form/protocol_legacy/sstp.html</summary>

[web/html/form/protocol_legacy/sstp.html](web/html/form/protocol_legacy/sstp.html)

Máy chủ · Không có · Chấp nhận · Quảng cáo địa chỉ máy chủ thay thế (máy chủ chuyển tiếp/chuyển tiếp cổng) trong thông tin đăng nhập và thông tin tài khoản đã xuất thay vì máy chủ bảng điều khiển. Thêm một mục nhập cho mỗi điểm cuối. · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.5.x). Tự động phát triển khi khách hàng được thêm vào. · Nguồn chứng chỉ · Máy khách với máy khách · Nội dung · Vào chéo · Proxy bên ngoài · Tạo chứng chỉ tự ký · Dải IP · Đường dẫn · Từ chối · Chứng chỉ TLS · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Chứng chỉ · Đường dẫn chứng chỉ · Đường dẫn chính · Chứng chỉ máy chủ · Khóa máy chủ · Số thiết bị đồng thời tối đa cho mỗi tài khoản, mỗi tài khoản có IP đường hầm riêng. Mặc định là 10, tối đa là 64. Không có 16 địa chỉ IP cho mỗi tài khoản và không có nghĩa là không giới hạn. · Sử dụng đường dẫn chứng chỉ TLS của bảng điều khiển · Đã hết hạn · Tự ký · Ghi chú

</details>

<a id="panel-template-56"></a>
<details>
<summary>form/protocol_legacy/vless.html</summary>

[web/html/form/protocol_legacy/vless.html](web/html/form/protocol_legacy/vless.html)

Mã hóa · Không có · Số lượng người dùng · Rõ ràng · Dòng chảy · Nhận khóa mới · ML-KEM-768 (Hậu lượng tử) · Ngẫu nhiên · Đặt lại · VLESS trên TLS hoặc REALITY trên phương tiện truyền tải TCP muốn xtls-rprx-vision. Để nó ở chế độ Không cho bất kỳ phương tiện di chuyển nào khác. · X25519 (không phải Hậu lượng tử) · Người dùng · Cài đặt người dùng · Cài đặt giao thức áp dụng cho mọi tài khoản được phục vụ trên đầu vào này. · Email · Dự phòng · Hạt giống Vision · Bảo mật · Đường dẫn

</details>

<a id="panel-template-57"></a>
<details>
<summary>form/protocol_legacy/wgc.html</summary>

[web/html/form/protocol_legacy/wgc.html](web/html/form/protocol_legacy/wgc.html)

Máy chủ · Chấp nhận · Cho phép các máy khách được kết nối liên lạc với nhau · Đồng thời tiếp cận khách hàng của các lượt gửi đến khác (cả hai lượt gửi đến đều phải kích hoạt tính năng này) · (Các) Điểm cuối thay thế (máy chủ chuyển tiếp/CDN: cổng) được ghi vào cấu hình máy khách được tạo và QR thay vì địa chỉ của máy chủ này. Khách hàng quay số đầu tiên hoạt động. Rời khỏi để sử dụng máy chủ bảng điều khiển. · Được chỉ định tự động khi lưu · Khối liền kề được quản lý tự động (10.7.x). Tự động phát triển khi khách hàng được thêm vào. · Máy khách với máy khách · Vào chéo · Proxy bên ngoài · Dải IP · Khóa chia sẻ trước · Từ chối · Khóa công khai của máy chủ · Gioi han nguoi dung · Chiến lược giới hạn người dùng · Khi một tài khoản đã đạt giới hạn thiết bị và một thiết bị khác kết nối: từ chối thiết bị mới hoặc chấp nhận thiết bị cũ nhất của tài khoản đó và ngắt kết nối. · Cổng · Tùy chọn bảo vệ đối xứng bổ sung. Máy chủ tạo khóa chia sẻ trước cho mỗi tài khoản; không cần chìa khóa thủ công. · Khe cắm thiết bị cho mỗi tài khoản. Mỗi vị trí có khóa, cấu hình và IP đường hầm riêng. Sử dụng cấu hình riêng trên từng thiết bị; sử dụng lại một cấu hình chia sẻ một khe cắm duy nhất. · Khóa công khai của máy chủ được tạo tự động khi lưu nội dung gửi đến. · Ghi chú

</details>

<a id="panel-template-58"></a>
<details>
<summary>form/reality_settings.html</summary>

[web/html/form/reality_settings.html](web/html/form/reality_settings.html)

Rõ ràng · Khóa cá nhân · Khóa công khai · Nhận chứng chỉ mới · Nhận hạt giống mới · Phiên bản khách hàng tối đa · Chênh lệch thời gian tối đa (ms) · Phiên bản khách hàng tối thiểu · mldsa65 Xác minh · ID ngắn · Hiển thị · Mục tiêu · Đặt lại

</details>

<a id="panel-template-59"></a>
<details>
<summary>form/sniffing.html</summary>

[web/html/form/sniffing.html](web/html/form/sniffing.html)

Đã kích hoạt · Không yêu cầu đặc biệt để giữ nguyên cài đặt mặc định · Tên miền bị loại trừ · IP bị loại trừ · Chỉ siêu dữ liệu · Chỉ tuyến đường

</details>

<a id="panel-template-60"></a>
<details>
<summary>form/stream/external_proxy.html</summary>

[web/html/form/stream/external_proxy.html](web/html/form/stream/external_proxy.html)

Máy chủ · Không có · Proxy bên ngoài · Cổng · Giống nhau · Buộc TLS · Ghi chú

</details>

<a id="panel-template-61"></a>
<details>
<summary>form/stream/stream_finalmask.html</summary>

[web/html/form/stream/stream_finalmask.html](web/html/form/stream/stream_finalmask.html)

Các khách hàng · Ngẫu nhiên · Người dùng · Mảng · dữ liệu nhị phân · Tốc độ tải xuống Brutal · Tốc độ tải lên Brutal · Tắc nghẽn · Bảng tùy chỉnh · Gỡ lỗi · Trì hoãn · Độ trễ (ms) · Tắt đường dẫn MTU Dis · Bắt buộc dùng Brutal · mảnh vỡ · Tiêu đề tùy chỉnh · Tiêu đề DNS · Tiêu đề DTLS 1.2 · Tiêu đề SRTP · Tiêu đề uTP · Tiêu đề Video WeChat · Tiêu đề WireGuard · Khoảng thời gian nhảy · Cổng hợp tác · Cửa sổ khởi tạo Conn · Cửa sổ luồng ban đầu · Giữ thời gian sống · Chiều dài · Cửa sổ Max Conn · Thời gian chờ tối đa không hoạt động · Luồng đến tối đa · Chia tối đa · Cửa sổ luồng tối đa · mKCP Bản gốc · Tiếng ồn · Mật khẩu xáo trộn · Gói · Khoảng đệm tối đa · Khoảng đệm tối thiểu · Thông số QUIC · Phạm vi Rand · Máy chủ · chuỗi · Mặt nạ TCP · UDP Hợp · Mặt nạ UDP · 0 = mặc định · Tên miền · Miền · Loại · Mật khẩu · Đặt lại

</details>

<a id="panel-template-62"></a>
<details>
<summary>form/stream/stream_grpc.html</summary>

[web/html/form/stream/stream_grpc.html](web/html/form/stream/stream_grpc.html)

Thẩm quyền · Đa chế độ · Tên dịch vụ

</details>

<a id="panel-template-63"></a>
<details>
<summary>form/stream/stream_httpupgrade.html</summary>

[web/html/form/stream/stream_httpupgrade.html](web/html/form/stream/stream_httpupgrade.html)

Máy chủ · Tên · Giá trị · Header yêu cầu · Đường dẫn

</details>

<a id="panel-template-64"></a>
<details>
<summary>form/stream/stream_hysteria.html</summary>

[web/html/form/stream/stream_hysteria.html](web/html/form/stream/stream_hysteria.html)

Thư mục · Chuỗi cố định · Mật khẩu Salamander tùy chọn. Để trống để tắt làm rối lưu lượng. · Cho phép TLS không an toàn · Lễ hội hóa trang · Nội dung phản hồi · Proxy ngược · Viết lại máy chủ · Tệp tĩnh · Mã trạng thái HTTP · Loại · Thời gian chờ UDP không hoạt động (giây) · URL ngược dòng · Tên · Giá trị · Header yêu cầu · Mật khẩu

</details>

<a id="panel-template-65"></a>
<details>
<summary>form/stream/stream_kcp.html</summary>

[web/html/form/stream/stream_kcp.html](web/html/form/stream/stream_kcp.html)

Hệ số CWND · Đường xuống (MB/s) · Cửa sổ gửi tối đa · Đường lên (MB/s)

</details>

<a id="panel-template-66"></a>
<details>
<summary>form/stream/stream_settings.html</summary>

[web/html/form/stream/stream_settings.html](web/html/form/stream/stream_settings.html)

Việc vận chuyển này không được hỗ trợ bởi giao thức đã chọn. Chọn một phương tiện vận chuyển tương thích để thay đổi cấu hình đang chạy. · Truyền tải

</details>

<a id="panel-template-67"></a>
<details>
<summary>form/stream/stream_sockopt.html</summary>

[web/html/form/stream/stream_sockopt.html](web/html/form/stream/stream_sockopt.html)

Tên giao diện · TCP không hoạt động (giây) · Khoảng thời gian duy trì TCP (giây) · TCP hết thời gian chờ dữ liệu chưa được xác nhận (mili giây) · Proxy quay số · Tắt · Thâm nhập · Chuyển hướng · Đánh dấu tuyến đường · Tắc nghẽn TCP · Phân đoạn tối đa TCP · Chỉ V6 · Chiến lược tên miền

</details>

<a id="panel-template-68"></a>
<details>
<summary>form/stream/stream_tcp.html</summary>

[web/html/form/stream/stream_tcp.html](web/html/form/stream/stream_tcp.html)

Ngụy trang · Tên · Lời yêu cầu · Phản ứng · Giá trị · Phương pháp · Đường dẫn · Header yêu cầu · Header phản hồi · Trạng thái · Tình trạng Mô tả · Phiên bản

</details>

<a id="panel-template-69"></a>
<details>
<summary>form/stream/stream_ws.html</summary>

[web/html/form/stream/stream_ws.html](web/html/form/stream/stream_ws.html)

Máy chủ · Tên · Giá trị · Header yêu cầu · Thời kỳ nhịp tim · Đường dẫn

</details>

<a id="panel-template-70"></a>
<details>
<summary>form/stream/stream_xhttp.html</summary>

[web/html/form/stream/stream_xhttp.html](web/html/form/stream/stream_xhttp.html)

Máy chủ · Tên · Giá trị · Header yêu cầu · Cài đặt tải xuống · Cài đặt luồng dạng JSON (tùy chọn) để kéo chiều tải xuống qua một transport riêng. Để trống thì cả hai chiều dùng chung transport này. · JSON không hợp lệ nên không thể lưu inbound: · Chế độ stream-one không cho phép Cài đặt tải xuống. Hãy xóa nó hoặc chọn chế độ khác. · Không được dùng header tên host ở đây. Hãy dùng ô Host phía trên. · Không dùng header gRPC · Không thể tắt một nửa phần đệm. Cả hai đầu của dải phải lớn hơn 0, hoặc để trống. · Khoảng cách gửi tối thiểu (ms) · Kích thước header tối đa (Byte) · Giá trị này không được âm. Để 0 nếu muốn nhân dùng mặc định. · Vị trí này chỉ chạy ở chế độ packet-up, mà chế độ đã bị đổi. Hãy xóa nó để lưu được. · Ở đây chỉ hỗ trợ body, header và cookie. · GET chỉ chạy được ở chế độ packet-up. Hãy chọn phương thức khác hoặc đổi chế độ. · XMUX · Tái dùng tối đa · Kết nối tối đa và đồng thời tối đa là hai chiến lược thay thế nhau. Hãy đặt một cái và để cái còn lại bằng 0. · Chu kỳ Keep-Alive (s) · Yêu cầu/kết nối tối đa · Tuổi kết nối tối đa (s) · Đồng thời tối đa · Kết nối tối đa · cơ thể · Mặc định (body) · Mặc định (POST) · Mặc định (path) · Mặc định (queryInHeader) · Mặc định (repeat-x) · GET (chỉ packet-up) · Tải lên vào bộ đệm tối đa · Kích thước tải lên tối đa (Byte) · Chế độ · Không có tiêu đề SSE · Byte đệm · Tiêu đề đệm · Phím đệm · Phương pháp đệm · Chế độ đệm Obfs · Vị trí đệm · Khóa trình tự · Vị trí trình tự · Khóa phiên · Vị trí phiên · Máy chủ truyền phát · Kích thước đoạn đường lên · Khóa dữ liệu đường lên · Vị trí dữ liệu đường lên · Phương thức HTTP đường lên · 0 (không giới hạn) · dữ liệu x_ · phiên x_ · giá trị âm không hợp lệ của maxHeaderBytes · Đường dẫn · Đặt lại

</details>

<a id="panel-template-71"></a>
<details>
<summary>form/tls_settings.html</summary>

[web/html/form/tls_settings.html](web/html/form/tls_settings.html)

Chứng chỉ số · Không có · Rõ ràng · Nội dung tập · Đường dẫn tập · Khóa cá nhân · Khóa công khai · Đặt chứng chỉ từ bảng điều khiển · Chứng chỉ · Tự động · Xây dựng chuỗi · Bộ mật mã · Vô hiệu hóa hệ thống gốc · Truy vấn bắt buộc ECH · Nhận chứng chỉ ECH mới · Phiên bản Min/Max · Tải một lần · Từ chối SNI không xác định · Chỉ định tên máy chủ · Tiếp tục phiên · Tùy chọn sử dụng · Đã hết hạn · Tự ký · Bảo vệ

</details>

<a id="panel-template-72"></a>
<details>
<summary>groups.html</summary>

[web/html/groups.html](web/html/groups.html)

Xóa · Đã tắt · Chỉnh sửa · Đầu vào · Thêm nhóm · Thay đổi nhóm áp dụng cho mọi thành viên. Thêm kết nối vào mới vào nhóm trước khi sử dụng. · Người dùng · Chưa có nhóm. Hãy thêm kết nối vào vào một nhóm trước. · Nhóm · Tên · Đã xảy ra lỗi

</details>

<a id="panel-template-73"></a>
<details>
<summary>inbounds.html</summary>

[web/html/inbounds.html](web/html/inbounds.html)

Hủy bỏ · Các khách hàng · Đóng · Xác nhận · Đã sao chép · Sao chép · Tạo · Xóa · Depleted · Depleting... · Đã tắt · Chỉnh sửa · Thông tin thêm · Đang tải · Đầu vào khách hàng · Không có dữ liệu. · Không có · Trực tuyến · Đã hết hạn · Thêm điểm vào · tổng cộng · Tổng mức sử dụng mọi lúc · Tự động làm mới · Khoảng thời gian · Rõ ràng · Sao chép điểm vào (Inbound) · Tất cả cài đặt của điểm vào này, trừ Cổng, IP nghe và máy khách, sẽ được áp dụng cho bản sao. · Xóa điểm vào (Inbound) · Xác nhận xóa điểm vào? (Inbound) · Kích hoạt · Địa chỉ · Ngày hết hạn · Xuất liên kết · Xuất nhập khẩu · Hành động chung · Bình thường · Nhập · Nhập inbound · Vào · Số lượng điểm vào · Dữ liệu gửi đến · Chỉnh sửa điểm vào (Inbound) · Không giới hạn · Thao tác · Đặt lại lưu lượng · Đặt lại lưu lượng cho tất cả điểm vào · Bạn có chắc chắn muốn đặt lại lưu lượng cho tất cả điểm vào không? · Xác nhận đặt lại lưu lượng? · đã chọn (các) lượt gửi đến · Giao thức này cần thiết lập phần phụ trợ VPN trước. Mở Cài đặt lõi và chạy Khởi tạo thiết lập, sau đó tạo lại thư đến. · Lõi của giao thức này chưa được cài đặt trên máy chủ này, kể từ đó chưa bao giờ được thiết lập hoặc gỡ cài đặt. Mở Cài đặt lõi và cài đặt nó, sau đó tạo lại thư đến. Vẫn có thể tắt hoặc xóa giao thức gửi đến hiện có của giao thức này. · Cài đặt lõi mở · Phần phụ trợ VPN chưa được thiết lập · Tổng tải lên/tải xuống · Tổng sử dụng · Lưu lượng · GRE là giao thức IP 47 và không có cổng · Sửa đổi nội bộ cũ UI · Cấu hình máy khách OpenVPN (.ovpn) · Sử dụng hộp thoại thêm/chỉnh sửa gửi đến cũ cho tất cả quản trị viên. Thay đổi tùy chọn này sẽ tải lại trang. · Cổng không hợp lệ (phải là 1-65535) · Cổng TCP không hợp lệ (phải là 1-65535) · Cổng UDP không hợp lệ (phải là 1-65535) · Cần có chứng chỉ OpenVPN - tạo chứng chỉ trước khi lưu · OpenVPN yêu cầu ít nhất một trong các TCP/UDP được kích hoạt · Khả dụng · Gói đăng ký · Xuống · Đầu tiên · Lên · Mã QR · Còn lại · Đặt lại · Tìm kiếm · Không hiển thị lại · Kết nối này không an toàn; Vui lòng không nhập thông tin nhạy cảm cho đến khi TLS được kích hoạt để bảo vệ dữ liệu của Bạn · Cảnh báo an ninh-Tiếng Việt by Ohoang7 · Cập nhật

</details>

<a id="panel-template-74"></a>
<details>
<summary>index.html</summary>

[web/html/index.html](web/html/index.html)

Tất cả · Hủy bỏ · Các khách hàng · Đóng · Xác nhận · Đã tắt · Chỉnh sửa · Đang tải · Trạng thái hệ thống · Quản lý · Trực tuyến · Kiểm tra tất cả · Lõi · Lỗi · Không hoạt động (không có đường vào) · Chưa cài đặt · Đang chạy · Đã dừng · Bỏ chọn tất cả · Thông tin · Tổng người dùng · Sao lưu · Ngày · Chọn các thành phần của tên tệp sao lưu. Bản xem trước hiển thị tên cuối cùng. · Tên miền · Tên panel · Tên tệp · Giờ · Tên tệp sao lưu · Sao lưu & Khôi phục Cơ sở dữ liệu · Kiểm tra cập nhật · Cấu hình · Số lượng kết nối · CPU · Thao tác · Thêm · Bí danh · a-z 0-9 _ - · Xóa · Xóa nguồn geo tùy chỉnh này? · Cập nhật ngay · Sửa · Định tuyến (ext:…) · Cập nhật lần cuối · Thêm geo tùy chỉnh · Sửa geo tùy chỉnh · Lưu · Trong quy tắc định tuyến dùng cột giá trị dạng ext:file.dat:tag (thay tag). · GeoSite / GeoIP tùy chỉnh · Loại · URL · Bí danh chỉ gồm chữ thường, số, - và _ · URL phải bắt đầu bằng http:// hoặc https:// · Đang tiến hành cài đặt, vui lòng không làm mới trang này. · Tải xuống · Thành lập TCP · Tải bản sao lưu bảng điều khiển dưới dạng tệp .zip. · Cập nhật tự động · Làm mới các tệp này mỗi ngày một lần. Khi tắt chúng vẫn tiếp tục hoạt động, nhưng các danh mục tên quy tắc định tuyến của bạn dần dần không còn khớp với những gì bạn mong đợi. · Các cơ sở dữ liệu này là nền tảng cho các quy tắc định tuyến. Hãy làm mới tại đây để có dữ liệu mới nhất. Tệp nào chưa được cài đặt sẽ tự động được tải xuống trong lần đầu tiên một quy tắc cần đến nó. · Đã cài đặt · Khởi động lại Xray · Đang cập nhật · Bản cập nhật chưa kết thúc · Đang khởi động · Bạn có chắc chắn muốn cập nhật geofile không? · Hành động này sẽ cập nhật tệp #filename#. · Tệp địa lý · Cập nhật tất cả · Thao tác này sẽ cập nhật tất cả các tập tin. · Khôi phục · Chọn bản sao lưu .zip để khôi phục. · Đã nhập cơ sở dữ liệu thành công · Điều này thay thế dữ liệu hiện tại bằng bản sao lưu 3x-ui đã tải lên. Địa chỉ và chứng chỉ của bảng này vẫn giữ nguyên nhưng các tài khoản và nội dung gửi đến của bảng này được thay thế và bạn sẽ đăng nhập bằng tên người dùng và mật khẩu của bảng đã nhập. Tiếp tục? · Đưa các thư đến, máy khách và lưu lượng truy cập từ cơ sở dữ liệu sao lưu 3x-ui. Cổng, đường dẫn và chứng chỉ của bảng này được giữ nguyên; bạn đăng nhập bằng thông tin đăng nhập của bảng đã nhập. · Nhập từ 3x-ui · Địa chỉ IP · Nhật ký trực tiếp · Nhật ký · Cập nhật thủ công · Cài đặt bản dựng do bạn tự cung cấp thay vì bản dựng mà bảng điều khiển tìm thấy. Dù bằng cách nào bạn cũng thấy cả hai phiên bản và xác nhận trước khi thay thế bất kỳ thứ gì. · RAM · Thời gian hoạt động · Tốc độ tổng thể · Vị trí bảng điều khiển · Lỗi lấy thông tin vị trí · Thời gian hoạt động Panel · Đã nhận · Khởi động lại · Đã gửi · Thời gian hoạt động Máy chủ · Dừng lại · Lưu trữ · Hoán đổi · Chuyển đổi hiển thị IP · Ổ cắm UDP · Đã có phiên bản mới: · Hủy cập nhật · Đang hủy... · Kiểm tra nhị phân · Một bản sao cơ sở dữ liệu của phiên bản · Panel đã khởi động lại và hiện chạy phiên bản · Cập nhật từ · Cập nhật hoàn tất · Quay lại bản dựng cũ hơn có thể gây ra sự cố: cài đặt và cơ sở dữ liệu có thể đã được di chuyển sang bản mới hơn và bảng điều khiển cũ hơn không biết cách đọc chúng. Một bản sao lưu cơ sở dữ liệu được thực hiện trước khi trao đổi. · Để tiếp tục, hãy nhập phiên bản bạn đang cài đặt: · Thay thế %FROM% bằng %TO% cũ hơn? · Vẫn hạ cấp · Đây là bản hạ cấp · Đang tải xuống · Cập nhật từ tập tin · Chọn tệp nhị phân trên máy tính này. Trình duyệt của bạn tải nó lên bảng điều khiển. · Cập nhật từ URL · Cung cấp một địa chỉ và bảng điều khiển sẽ tự tải xuống địa chỉ đó từ máy chủ. Sử dụng tùy chọn này khi máy chủ có thể truy cập tệp nhưng bạn không thể tải tệp lên. · Bảng điều khiển tự tải xuống nội dung này, vì vậy địa chỉ phải có thể truy cập được từ máy chủ. Cung cấp liên kết trực tiếp tới mã nhị phân vpn-ui chứ không phải trang về nó. · Đang cài đặt · Thay thế tệp nhị phân đang chạy và khởi động lại bảng điều khiển. · Đã có bản cập nhật · Bản phát hành này không có ghi chú. · Ghi chú phát hành · Tệp nhị phân này giống với phiên bản mà bảng điều khiển đang chạy. · Đã tải lên, đang chờ xác nhận · Đang cập nhật. Bảng điều khiển đang khởi động lại, vì vậy hãy tải lại trang này trong giây lát. · Không thể so sánh phiên bản nhị phân này với phiên bản đang chạy. · Đang tải lên · Tải lên · thùng chứa · Không · Có · Ảo hóa · Dịch vụ VPN · Bảng điều khiển này gửi lõi Xray đã được ghim, vá lỗi được gói vào tệp nhị phân. Không được phép thay đổi hoặc cập nhật phiên bản cốt lõi. · Lõi Xray đã bị khóa · Đã xảy ra lỗi khi chạy Xray · Xray · Dừng · Không xác định · Phiên bản · Hãy lựa chọn thận trọng, vì các phiên bản cũ có thể không tương thích với các cấu hình hiện tại. · Bạn có chắc chắn muốn thay đổi phiên bản Xray không? · Hành động này sẽ thay đổi phiên bản Xray thành #version#. · Bị chặn · Đóng và không hiển thị lại · Lịch sử CPU · Khoảng thời gian lấy mẫu: {{ .Seconds }} giây; {{ .Points }} điểm dữ liệu. · Gỡ lỗi · trực tiếp · Bản phân phối này nằm ngoài mục tiêu triển khai được đề xuất. Các gói máy chủ hoặc mô-đun hạt nhân được yêu cầu bởi một số giao thức có thể không khả dụng. · Bộ lọc: · hạt nhân · Thông báo · ủy nhiệm · Phân phối mục tiêu · Phân phối không được hỗ trợ · Cảnh báo · Khả dụng · Số dư lưu lượng · Không giới hạn · Đã dùng · Nhật ký truy cập · Không hiển thị lại · Kết nối này không an toàn; Vui lòng không nhập thông tin nhạy cảm cho đến khi TLS được kích hoạt để bảo vệ dữ liệu của Bạn · Cảnh báo an ninh-Tiếng Việt by Ohoang7

</details>

<a id="panel-template-75"></a>
<details>
<summary>login.html</summary>

[web/html/login.html](web/html/login.html)

Đăng nhập · Cài đặt bảng điều khiển · Xin chào · Ẩn mật khẩu · Hiện mật khẩu · Chào mừng · Nhập mã từ ứng dụng xác thực của bạn để hoàn tất đăng nhập. · Ngôn ngữ · Mật khẩu · Mã · Tên người dùng

</details>

<a id="panel-template-76"></a>
<details>
<summary>modals/account_info_modal.html</summary>

[web/html/modals/account_info_modal.html](web/html/modals/account_info_modal.html)

Sao chép · Đã tắt · Tải xuống · Kích hoạt · Thông tin thêm · Đầu vào khách hàng · Trực tuyến · Người thay đổi · Đông lạnh · Thông tin tài khoản · Lưu lượng được xác định theo đầu vào · Tự động gia hạn · Sự kiện cũ hơn · Không có sự kiện đã ghi. Các thay đổi trước khi bắt đầu ghi không khả dụng. · Đã cập nhật tài khoản · Giới hạn IP · Lần gia hạn cuối · Tốc độ tải xuống và tải lên (~10 giây) · Không có đầu vào · Không có gì để bàn giao cho giao thức này. · Tổng lưu lượng · Đã gia hạn khách. · GRE không được bao gồm trong gói đăng ký. · ngày · Hết hạn · vào trong · Không bao giờ · Không giới hạn · ID trò chuyện Telegram · Lưu lượng không rõ đầu vào · Lưu lượng này đã được tính trong tổng tài khoản. Không rõ đầu vào; chỉ cộng một lần vào lưu lượng đã xác định theo đầu vào. · Tạo lúc · Xuất PDF · Xuất TXT · Giao thức · Nhật ký · ID từ xa · Thêm thông tin · Đã hết hạn · Gói đăng ký · Địa chỉ · Mật khẩu · Truyền tải · Tên người dùng

</details>

<a id="panel-template-77"></a>
<details>
<summary>modals/admin_modal.html</summary>

[web/html/modals/admin_modal.html](web/html/modals/admin_modal.html)

Đóng · Đã tắt · Kích hoạt · Hoạt động máy khách · Truy cập cài đặt lõi · Truy cập điểm vào · Cho phép Trạng thái hệ thống · Truy cập cài đặt bảng điều khiển · Truy cập cài đặt Xray · Thao tác hàng loạt · Tạo người dùng · Tạo điểm vào · Quyền tùy chỉnh · Xóa người dùng · Xóa điểm vào · Chỉnh sửa người dùng · Chỉnh sửa điểm vào · Cho phép đóng băng tài khoản khách hàng · Giữ một chủ sở hữu đang hoạt động hoặc chỉ định siêu quản trị viên khác trước. · Quản lý nút và vị trí · Quản lý Tổng quan · Quản lý đại lý · Biệt danh · Chủ sở hữu vẫn quản lý quản trị viên và vai trò khi không có quyền siêu quản trị viên. · Mật khẩu · Để trống để giữ mật khẩu hiện tại · Quyền · Quyền được kế thừa từ vai trò này và cập nhật khi vai trò thay đổi. · Tên vai trò · Chọn tất cả · Quản trị viên cấp cao · Tất cả quyền đều được bật. Thao tác được bảo vệ vẫn chỉ dành cho chủ sở hữu. · Tên người dùng · Xem nhóm · Chọn nhóm của quản trị viên. Quyền truy cập đầu vào tự động theo các nhóm này. Các quyền kiểm soát riêng những thao tác được phép. · Tạo nhóm · Xóa nhóm · Sửa nhóm · Chưa có nhóm. Hãy thêm kết nối vào vào một nhóm trước. · Nhóm · Chắc chắn

</details>

<a id="panel-template-78"></a>
<details>
<summary>modals/awg_config_modal.html</summary>

[web/html/modals/awg_config_modal.html](web/html/modals/awg_config_modal.html)

Đã sao chép · Sao chép · Tải xuống · Cấu hình AmneziaWG · Chưa có cấu hình AmneziaWG nào cho tài khoản này.

</details>

<a id="panel-template-79"></a>
<details>
<summary>modals/client_bulk_modal.html</summary>

[web/html/modals/client_bulk_modal.html](web/html/modals/client_bulk_modal.html)

Các khách hàng · Đóng · Bình luận · Số lượng người dùng · Bắt đầu ở Lần Đầu · Khoảng thời gian · Đầu tiên · Cuối cùng · Phương pháp · Hậu tố · Tiền tố · Đã thêm vào mọi tài khoản trong đợt. · Máy chủ tạo ra thông tin xác thực riêng cho từng tài khoản. Thay đổi từng cái một từ danh sách khách hàng. · Hãy chọn ít nhất một đầu vào ở thẻ Đầu vào. · Đồng hồ bắt đầu khi chúng kết nối lần đầu chứ không phải khi bạn lưu. · Đầu vào · đã chụp · trong số những tên này đã thuộc về một tài khoản. Một email phải là duy nhất trong mỗi lần gửi đến, vì vậy máy chủ sẽ từ chối toàn bộ lô. · Lô này sẽ không tạo ra gì. Kiểm tra số lượng hoặc số đầu tiên và số cuối cùng. · thêm · Tổng lưu lượng · Tám ký tự x đại diện cho tên ngẫu nhiên mà mỗi tài khoản được đặt khi nó được tạo. · Đặt lại lưu lượng truy cập trong chu kỳ này. 0 tắt nó đi. · Gia hạn mỗi lần · Một người dùng không thể thuộc hai đầu vào l2tp, pptp hoặc ikev2 cùng lúc. Các giao thức này dùng chung một tiến trình không cho biết lần đăng nhập thuộc về đầu vào nào, nên người dùng sẽ luôn được phục vụ bởi đầu vào có id nhỏ hơn. · Chọn tất cả · ngày · Hết hạn · Không bao giờ · Không giới hạn · Danh tính · Xem trước · ID trò chuyện Telegram · Không được liên kết · Sử dụng thời lượng · Chọn ngày · 0 = không hết hạn · 0 = không giới hạn (đơn vị: GB) · Thay đổi nhóm áp dụng cho mọi thành viên. Thêm kết nối vào mới vào nhóm trước khi sử dụng. · Chưa có nhóm. Hãy thêm kết nối vào vào một nhóm trước. · Nhóm · Tiền tố+Số+Hậu tố · Ngẫu nhiên · Ngẫu nhiên+Tiền tố · Ngẫu nhiên+Tiền tố+Số · Ngẫu nhiên+Tiền tố+Số+Hậu tố · Số ngày cho mỗi GB · Chắc chắn

</details>

<a id="panel-template-80"></a>
<details>
<summary>modals/client_membership_modal.html</summary>

[web/html/modals/client_membership_modal.html](web/html/modals/client_membership_modal.html)

Hủy bỏ · Đóng · Bình luận · Tải xuống sau ngưỡng · Cần gói không giới hạn, ngưỡng lớn hơn 0 và tốc độ tải xuống, tải lên. · Hiện mức sử dụng hợp lý trên trang đăng ký · Áp dụng tốc độ bình thường cho đến khi chu kỳ đạt ngưỡng. Sau đó áp dụng giới hạn thấp hơn cho mỗi chiều. · Ngưỡng lưu lượng · Sử dụng hợp lý · Dữ liệu không giới hạn · Tải lên sau ngưỡng · Ghi hoạt động kết nối · Ghi IP nguồn và tên miền đích quan sát được khi máy khách này dùng Xray cục bộ. · Bắt đầu ở Lần Đầu · Khoảng thời gian · Thêm người dùng · Tài khoản này đã hết hạn. Nhập số ngày mới để đặt hạn mới; nếu không sửa ô này thì hạn cũ được giữ nguyên. · Xác thực · Tự động gia hạn · Sau khi lưu, gói đăng ký tự động gia hạn khi hết dung lượng hoặc hết hạn. · Giới hạn tự động gia hạn · 0 cho phép tự động gia hạn không giới hạn · Để trống ô để dùng dung lượng hoặc thời hạn của gói hiện tại. Nhập 0 nếu không giới hạn. · Số lần gia hạn còn lại · Đặt lại bộ đếm số lần gia hạn thành công · Số lần đã gia hạn · Việc thay đổi một trong những tùy chọn này sẽ ghi nhật ký tài khoản khỏi mọi thư đến sử dụng tài khoản đó cho đến khi người đăng ký cập nhật cấu hình của họ. · Thông tin xác thực · Một bộ cho mỗi tài khoản, được chia sẻ bởi mọi người phục vụ tài khoản đó. Một trường chỉ được sử dụng bởi các giao thức được liệt kê bên cạnh nó. · Đồng hồ bắt đầu khi chúng kết nối lần đầu chứ không phải khi bạn lưu. · Chỉnh sửa người dùng · Tắt, tạm dừng tài khoản mỗi lần gửi đến cùng một lúc. · Đầu vào · Giới hạn thiết bị · Giới hạn thiết bị chỉ có thể nhỏ hơn giới hạn của đầu vào. Số lớn hơn sẽ bị hạ về giá trị của đầu vào, vì địa chỉ của mỗi tài khoản được cấp thành một khối có kích thước đó. · Số thiết bị dùng đồng thời cho tài khoản này. Để trống là theo đầu vào. · Giới hạn tải xuống · Theo đầu vào · Giới hạn IP · Số địa chỉ nguồn đồng thời. 0 là theo đầu vào. · 0 = không giới hạn, nên trên một đầu vào có giới hạn tốc độ thì tài khoản này được miễn. Để trống để theo đầu vào. Nếu tài khoản thuộc nhiều đầu vào, giới hạn chặt nhất sẽ được áp dụng. KB/s và MB/s là byte mỗi giây (cơ số 1024); Mbps là megabit mỗi giây. · Giới hạn chỉ áp dụng cho giao thức đã chọn có hỗ trợ. Giới hạn IP đếm địa chỉ nguồn đồng thời, không đếm thiết bị vật lý sau cùng một NAT. · Giới hạn tải lên · Mọi ô ở đây đều để trống theo mặc định, nghĩa là tài khoản này theo thiết lập của các đầu vào mà nó thuộc về. Điền một ô để ghi đè đầu vào chỉ riêng cho tài khoản này. · tên người dùng Naive · Không có đầu vào · Tài khoản vẫn giữ thông tin đăng nhập, hạn mức và lịch sử sử dụng, nhưng không có gì phục vụ nó: chỉ kết nối được khi chọn một đầu vào. · Tái tạo · Thời hạn gói (ngày) · Đặt lại lưu lượng truy cập trong chu kỳ này. 0 tắt nó đi. · Gia hạn mỗi lần · Một người dùng không thể thuộc hai đầu vào l2tp, pptp hoặc ikev2 cùng lúc. Các giao thức này dùng chung một tiến trình không cho biết lần đăng nhập thuộc về đầu vào nào, nên người dùng sẽ luôn được phục vụ bởi đầu vào có id nhỏ hơn. · Bí mật · Chọn tất cả · Inbound 2022-blake3 giữ khoá riêng, được tạo cho từng thành viên, và không dùng mật khẩu ở trên. Hãy mở cấu hình hoặc QR của nó để đưa cho khách giá trị đúng. · Mật khẩu là base64 của độ dài khóa mà Shadowocks-2022 yêu cầu. Mọi giao thức khác đều chấp nhận nó như một chuỗi thông thường. · ngày · Đã hết hạn · Hết hạn · vào trong · Trái · Tháng · Không bao giờ · Khách hàng mới · Điền vào khi bạn nhập. · Không giới hạn · Đã dùng · Năm · Danh tính · Giới hạn · Đã kết nối · Kết nối Telegram · Đã sao chép liên kết kết nối · Sao chép liên kết kết nối · Chọn và sao chép liên kết kết nối trong ô · Ngắt kết nối Telegram · Chưa kết nối · Tạo liên kết mới · ID trò chuyện Telegram · Liên kết hết hạn · Không được liên kết · Cập nhật trạng thái Telegram · không được sử dụng bởi bất kỳ thư đến nào được chọn · Sử dụng thời lượng · Chọn ngày · UUID · tên người dùng VPN · 0 = không hết hạn · 0 = không giới hạn (đơn vị: GB) · Thay đổi nhóm áp dụng cho mọi thành viên. Thêm kết nối vào mới vào nhóm trước khi sử dụng. · Chưa có nhóm. Hãy thêm kết nối vào vào một nhóm trước. · Nhóm · Email · Kích hoạt · Đặt lại lưu lượng · Xác nhận đặt lại lưu lượng? · Tổng lưu lượng · Số ngày cho mỗi GB · The quang cao · Dat the cho CHI MOT tai khoan nay se dua TOAN BO inbound len cac rele trung gian cua Telegram. Moi tai khoan khac tren inbound do cung di thang ra tu may chu nay, va cac quy tac dinh tuyen Xray cua ban khong con ap dung cho bat ky tai khoan nao. Go the khoi tat ca tai khoan o day de lay lai dinh tuyen. · Quang ba mot kenh tai tro bang the tu @MTProxybot. Hay doc canh bao truoc khi bat: no tat dinh tuyen Xray cho moi tai khoan tren inbound nay. · 32 ky tu thap luc phan tu @MTProxybot · Mật khẩu · Lưu · ID đăng ký · Chắc chắn

</details>

<a id="panel-template-81"></a>
<details>
<summary>modals/dns_presets_modal.html</summary>

[web/html/modals/dns_presets_modal.html](web/html/modals/dns_presets_modal.html)

Cài đặt · Gia đình

</details>

<a id="panel-template-82"></a>
<details>
<summary>modals/gre_config_modal.html</summary>

[web/html/modals/gre_config_modal.html](web/html/modals/gre_config_modal.html)

Đã sao chép · Đã tắt · IPv4 công cộng của bộ định tuyến · Nhập IPv4 công cộng của bộ định tuyến khách hàng này. Để trống cho địa chỉ động. Lưu để tạo lại cấu hình. · Tải xuống .txt · Cổng (tuyến đường mặc định của họ) · Hình thức gửi đi của nó, theo từng hộp · Thiết lập Linux (bấm để sao chép) · Thiết lập MikroTik RouterOS (bấm để sao chép) · Địa chỉ máy chủ ("điều khiển từ xa") của họ · Địa chỉ đường hầm của họ · Chưa có khe ngang hàng GRE nào tồn tại. Chỉnh sửa tài khoản khách hàng, nhập IP công cộng của bộ định tuyến hoặc để trống cho địa chỉ động, sau đó lưu. · Sử dụng đầu vào này làm đầu ra · /32 trong khối tài khoản này, không phải cặp /30 · Đóng gói FOU · Cảng FOU · Cài đặt GRE · Phiên bản IKE · ID IPsec cục bộ · IPsec tùy chọn: cả GRE được mã hóa và GRE trần đều được chấp nhận. · Khóa chia sẻ trước IPsec · ID IPsec từ xa · Yêu cầu IPsec: GRE trần từ khách hàng này sẽ bị loại bỏ. · để trống · để trống, cả hai bên đều lấy được giá trị như nhau · để trống trên máy chủ đơn lẻ · Địa chỉ địa phương · TTL bên ngoài là mỗi bên và không cần phải khớp · Địa chỉ đường hầm ngang hàng · Địa chỉ máy chủ · danh tính mà bảng NÀY trình bày · Địa chỉ công cộng của máy chủ từ xa thuộc trường Peer IP của tài khoản này. Chỉ để trống cả hai địa chỉ cho GRE thô động; FOU yêu cầu một thiết bị ngang hàng được ghim. · thư đến này chấp nhận bất kỳ danh tính nào từ ngang hàng · thư đến này chấp nhận một trong hai, nên bật hoặc tắt cả hai đều hoạt động · chuyến đi này mong đợi GRE trần · thư đến này không sử dụng FOU cho thiết bị ngang hàng này · việc gửi đến này yêu cầu IKEv2 · MTU hiệu dụng của lần nhập này · bảng này, khi phía xa chạm tới nó · khe ngang hàng này được ghim và bọc trong UDP · Địa chỉ đường hầm · Không được mã hóa: đường hầm này mang văn bản rõ ràng. · Lưu

</details>

<a id="panel-template-83"></a>
<details>
<summary>modals/inbound_info_modal.html</summary>

[web/html/modals/inbound_info_modal.html](web/html/modals/inbound_info_modal.html)

Bình luận · Đã sao chép · Sao chép · Depleted · Đã tắt · Tên miền · Tải xuống · Đã kích hoạt · Mã hóa · Máy chủ · Lần online gần nhất · Không có · ngày · Đông lạnh · Proxy bên ngoài · Dòng chảy · Giới hạn IP · Lịch sử IP · Xóa Lịch sử · Địa chỉ · Người dùng · Tạo lúc · Cổng đích · Chi tiết · Email · Kích hoạt · Ngày hết hạn · Mạng · Cổng · Địa chỉ mục tiêu · Tổng lưu lượng · Cập nhật · Cấu hình · URL · Liên kết JSON · Giữ sống · Chế độ · Không điều chỉnh hạt nhân · Liên kết đăng ký · Đăng ký URL · ID trò chuyện Telegram · Lỗi tải IP · Liên kết · Bảo mật · IP được phép · Khóa chia sẻ · Khóa công khai · Khoá bí mật · Mật khẩu · Đường dẫn · Giao thức · Còn lại · Bảo vệ · Trạng thái · Truyền tải · Sử dụng · Tên người dùng

</details>

<a id="panel-template-84"></a>
<details>
<summary>modals/inbound_modal.html</summary>

[web/html/modals/inbound_modal.html](web/html/modals/inbound_modal.html)

Hủy bỏ · Đóng · Khoảng thời gian · Giới hạn truy cập · CA, chứng chỉ máy chủ và đường dẫn khóa máy chủ đều được yêu cầu · bắt buộc phải có chứng chỉ CA và chứng chỉ máy chủ · bật TCP, UDP hoặc cả hai · Proxy bên ngoài · Danh tính · Trình nghe · Mạng · Chính sách · cổng phải từ 1 đến 65535 · Chế độ PSK cần có khóa chia sẻ trước · Tổng lưu lượng · Bảo vệ · giao thức này sẽ không khởi động nếu không có chứng chỉ và khóa máy chủ · cài đặt · Đánh hơi · cổng TCP phải từ 1 đến 65535 · TLS-Crypt đang bật nên cần có key của nó · TLS-Crypt đang bật nên cần có đường dẫn khóa của nó · Giao vận · cổng UDP phải từ 1 đến 65535 · sự kết hợp XHTTP này là một trong những lõi từ chối hoàn toàn · Không có gì ngăn cản điều này. · Phải chọn ít nhất một mật mã · Khách hàng Clash và mihomo sẽ không nhận được thư gửi đến này · Vẫn tạo · Cổng phải là số nguyên từ 1 đến 65535 · Chứng chỉ tự ký - cảnh báo khách hàng IKEv2 · Chứng chỉ tự ký - báo trước Windows SSTP · Ứng dụng khách SSTP Windows tích hợp từ chối các chứng chỉ tự ký trừ khi bạn nhập CA vào kho lưu trữ Cơ quan cấp chứng chỉ gốc đáng tin cậy của máy VÀ đặt NoCertRevocationCheck=1 trong sổ đăng ký. Không có tùy chọn 'bỏ qua chứng chỉ' trong máy khách Windows gốc. Đối với người dùng thực, hãy ưu tiên chứng chỉ do CA ký được liên kết với tên máy chủ. Vẫn tạo chứng chỉ tự ký? · Máy khách IKEv2 Windows/iOS/Android gốc từ chối chứng chỉ tự ký trừ khi bạn nhập CA được tạo vào nguồn gốc đáng tin cậy của thiết bị. Ưu tiên chứng chỉ do CA ký được liên kết với tên máy chủ cho người dùng thực. Vẫn tạo chứng chỉ máy chủ CA + tự ký? · Chắc chắn

</details>

<a id="panel-template-85"></a>
<details>
<summary>modals/membership_info_modal.html</summary>

[web/html/modals/membership_info_modal.html](web/html/modals/membership_info_modal.html)

Sao chép · Đã tắt · Tải xuống · Kích hoạt · Thông tin thêm · Ngoại tuyến · Lưu lượng được xác định theo đầu vào · Không có gì để bàn giao cho giao thức này. · Hết hạn · Lưu lượng không rõ đầu vào · Lưu lượng này đã được tính trong tổng tài khoản. Không rõ đầu vào; chỉ cộng một lần vào lưu lượng đã xác định theo đầu vào. · Xuất PDF · Xuất TXT · Giao thức · ID từ xa · Địa chỉ · Mật khẩu · Truyền tải · Tên người dùng

</details>

<a id="panel-template-86"></a>
<details>
<summary>modals/nord_modal.html</summary>

[web/html/modals/nord_modal.html](web/html/modals/nord_modal.html)

Đã tắt · Đã kích hoạt · Đăng nhập · Đăng xuất · Không tìm thấy máy chủ nào cho quốc gia đã chọn · Đã thêm đường đi NordVPN · Đã cập nhật đường đi NordVPN · Mã truy cập · Thêm thư đi · Tất cả thành phố · Thành phố · Quốc gia · Tải · Trạng thái đầu ra · Khóa riêng · Máy chủ · cài đặt · Đặt lại · Lưu

</details>

<a id="panel-template-87"></a>
<details>
<summary>modals/prompt_modal.html</summary>

[web/html/modals/prompt_modal.html](web/html/modals/prompt_modal.html)

Hủy bỏ · Chắc chắn

</details>

<a id="panel-template-88"></a>
<details>
<summary>modals/qrcode_modal.html</summary>

[web/html/modals/qrcode_modal.html](web/html/modals/qrcode_modal.html)

Đã sao chép · Gói đăng ký · Sử dụng IPv4 cho máy chủ

</details>

<a id="panel-template-89"></a>
<details>
<summary>modals/representative_role_modal.html</summary>

[web/html/modals/representative_role_modal.html](web/html/modals/representative_role_modal.html)

Cho phép mọi nhóm · Nhóm được phép · Vai trò đại diện · Tất cả người dùng · Tạo · Xóa · Vô hiệu hóa quyền xem khi hết hạn mức · Ngắt kết nối người dùng khi đại lý bị vô hiệu hóa · Ngắt kết nối người dùng khi hết hạn mức của đại lý · Hạn mức lưu lượng tối đa mỗi người dùng (GB) · Số người dùng tối đa · Hạn mức lưu lượng tối thiểu mỗi người dùng (GB) · Tên · Người dùng riêng · Xem · Đặt lại mức sử dụng · Thu hồi đăng ký · Chỉnh sửa · Quyền quản lý người dùng

</details>

<a id="panel-template-90"></a>
<details>
<summary>modals/reseller_modal.html</summary>

[web/html/modals/reseller_modal.html](web/html/modals/reseller_modal.html)

Đóng · Chỉnh sửa · Đại lý phải thiết lập ứng dụng xác thực của mình trước khi dùng bảng điều khiển. Gỡ yêu cầu này không tắt xác thực đã được bật. · Yêu cầu xác thực hai yếu tố · Hoạt động máy khách · Cho phép đóng băng tài khoản khách hàng · Chưa có nhóm. Hãy thêm kết nối vào vào một nhóm trước. · Chọn nhóm của đại lý. Thay đổi đầu vào của nhóm được áp dụng tự động. Vai trò đại lý giới hạn các nhóm có thể được gán. · Nhóm · Nạp tiền tối thiểu (GB) · Cho phép Trạng thái hệ thống · Trang Trạng thái hệ thống mô tả chính máy chủ: nhân hệ thống, CPU, ổ đĩa, IP công khai, các bản cập nhật của bảng điều khiển. Không có gì trong đó thuộc phần việc của đại lý, nên mặc định trang này không được cấp. Bật tùy chọn này để đại lý mở được trang Trạng thái hệ thống và trang đó hiện trong thanh bên của họ. · Quản lý Tổng quan · Phần tổng quan là của họ chỉ để đọc hay cũng có thể hành động. Tổng quan về Nhu cầu Cho phép, đây là trang hiển thị các điều khiển này. Lưu ý rằng mỗi một trong số chúng (đổi tên bảng điều khiển, các nút Xray, tệp địa lý) cũng cần có quyền mà vai trò của người bán lại không mang theo, do đó, bản thân công tắc này không cho thấy người bán lại hiện không thể sử dụng điều gì. Ở đây, khoản tài trợ đã tồn tại vào ngày một trong những hành động đó trở thành của họ. · Kích hoạt · Biệt danh · Mật khẩu · Để trống để giữ mật khẩu hiện tại · Thêm GB vào số dư của đại lý này. Lượng thêm vào đi thẳng vào phần lưu lượng họ có thể bán. · Vai trò đại diện · Chọn tất cả · Số dư lưu lượng · Số dư tính bằng GB mà đại lý này dùng để tạo tài khoản. Tạo một tài khoản 10 GB sẽ trừ 10 GB từ số dư đó. Khi xóa một tài khoản hoặc bớt lưu lượng của nó, chỉ phần khách hàng chưa dùng đến mới được hoàn lại. · Không giới hạn · Bỏ qua việc kiểm tra số dư. Mức tiêu thụ vẫn được ghi nhận, nên nếu sau này bật giới hạn thì mọi thứ họ đã bán đều được tính vào. · Tên người dùng · Thêm vai trò · Chưa có vai trò nào. Thêm một vai trò đầu tiên. · Chọn vai trò · Đã xảy ra lỗi · Chắc chắn

</details>

<a id="panel-template-91"></a>
<details>
<summary>modals/ssh_config_modal.html</summary>

[web/html/modals/ssh_config_modal.html](web/html/modals/ssh_config_modal.html)

Đã sao chép · Sao chép · Tải xuống · Chi tiết kết nối · Chưa có cấu hình SSH nào cho tài khoản này. · Chia sẻ liên kết (quét hoặc nhập) · sing-box gửi đi · Cấu hình SSH

</details>

<a id="panel-template-92"></a>
<details>
<summary>modals/text_modal.html</summary>

[web/html/modals/text_modal.html](web/html/modals/text_modal.html)

Đã sao chép · Sao chép

</details>

<a id="panel-template-93"></a>
<details>
<summary>modals/two_factor_modal.html</summary>

[web/html/modals/two_factor_modal.html](web/html/modals/two_factor_modal.html)

Hủy bỏ · Xác nhận · Đã sao chép · Mật khẩu hiện tại · 1. Quét mã QR này trong ứng dụng xác thực hoặc sao chép mã token gần mã QR và dán vào ứng dụng · 2. Nhập mã từ ứng dụng · Để thiết lập xác thực hai yếu tố, hãy thực hiện các bước sau:

</details>

<a id="panel-template-94"></a>
<details>
<summary>modals/warp_modal.html</summary>

[web/html/modals/warp_modal.html](web/html/modals/warp_modal.html)

Tạo · Xóa · Đã tắt · Đã kích hoạt · Thông tin thêm · Tổng lưu lượng · Khóa cá nhân · Loại tài khoản · Đã bật thiết bị · Thiết bị ID · Mẫu thiết bị · Tên thiết bị · Chìa khóa · Khóa cấp phép · Vai trò · Dữ liệu WARP+ · Khóa cấp phép WARP/WARP+ · Mã truy cập · Thông tin tài khoản · Thêm thư đi · Trạng thái đầu ra · cài đặt · Đặt lại · Cập nhật · Sử dụng

</details>

<a id="panel-template-95"></a>
<details>
<summary>modals/warp_socks_modal.html</summary>

[web/html/modals/warp_socks_modal.html](web/html/modals/warp_socks_modal.html)

Đóng · Chọn cách định tuyến qua Cloudflare WARP: · Tất WARP (WARP-CLI chính thức) · Thêm SOCKS ra ngoài · SOCKS outbound added — Xray now routes through the local WARP proxy. · Cài đặt warp-cli Cloudflare chính thức trên máy chủ và chạy nó ở chế độ proxy SOCKS5 trên cổng đã chọn. Sau đó, thêm thư đi để định tuyến Xray qua 127.0.0.1:&lt;port&gt;. · Cài đặt và kết nối · Cổng SOCKS5 · Cài đặt lại · Gỡ cài đặt · WARP WireGuard · Thành công

</details>

<a id="panel-template-96"></a>
<details>
<summary>modals/wgc_config_modal.html</summary>

[web/html/modals/wgc_config_modal.html](web/html/modals/wgc_config_modal.html)

Đã sao chép · Sao chép · Tải xuống · Chưa có cấu hình WireGuard nào cho tài khoản này. · Cấu hình WireGuard

</details>

<a id="panel-template-97"></a>
<details>
<summary>modals/xray_balancer_modal.html</summary>

[web/html/modals/xray_balancer_modal.html](web/html/modals/xray_balancer_modal.html)

Đóng · Dự phòng · Tải ít nhất · Ping ít nhất · Ngẫu nhiên · Vòng Robin · Bộ chọn · Chiến lược · Chuyển đổi dự phòng · Kết nối đi dự phòng · Sử dụng kết nối chính khi còn hoạt động. Nếu kết nối chính gặp lỗi, chọn kết nối dự phòng khả dụng có độ trễ thấp nhất. · Kết nối đi chính · Chuyển đổi dự phòng cổng · Số lần kiểm tra thường mỗi lượt · Kết nối khẩn cấp · Số lần kiểm tra khẩn cấp mỗi lượt · Khoảng kiểm tra khẩn cấp · Khoảng kiểm tra thông thường · Giới hạn độ trễ (ms) · Phút · Giây · Kết nối dự phòng theo thứ tự · Thẻ · thẻ duy nhất · Chắc chắn

</details>

<a id="panel-template-98"></a>
<details>
<summary>modals/xray_dns_modal.html</summary>

[web/html/modals/xray_dns_modal.html](web/html/modals/xray_dns_modal.html)

Đóng · Xác nhận · Cổng · Truy vấn cuối cùng · Bỏ qua dự phòng · Tắt bộ nhớ đệm · Tên miền · Các IP Dự Kiến · Chiến lược truy vấn · IP không mong muốn · Địa chỉ

</details>

<a id="panel-template-99"></a>
<details>
<summary>modals/xray_fakedns_modal.html</summary>

[web/html/modals/xray_fakedns_modal.html](web/html/modals/xray_fakedns_modal.html)

Đóng · Xác nhận · Mạng con nhóm IP · Kích thước bể bơi

</details>

<a id="panel-template-100"></a>
<details>
<summary>modals/xray_outbound_modal.html</summary>

[web/html/modals/xray_outbound_modal.html](web/html/modals/xray_outbound_modal.html)

Đóng · Khóa chia sẻ trước IPsec · Đã nhập liên kết thành công... · Liên kết sai! · Đối tượng XHTTP phải là đối tượng JSON · Đang kết nối lại · Đã kết nối · Nhóm xác thực · Chế độ xác thực · Xác thực PPP · Đặt tất cả bốn tiêu đề hoặc không đặt gì: chúng thay thế bốn loại gói lại với nhau, do đó, một phần tập hợp sẽ phá vỡ một nửa trong số chúng. · Chứng chỉ CA · Đường dẫn chứng chỉ CA · Chứng chỉ ứng dụng khách · Đường dẫn chứng chỉ ứng dụng khách · Xuống · Địa chỉ · Chỉ thị bổ sung · Chỉ thị được đính kèm nguyên văn. Không bao giờ dán khóa nội tuyến, khối tls-auth hoặc tls-crypt tại đây: trường này không được coi là bí mật nên bất kỳ ai có thể liệt kê các đường ra đều có thể đọc được. Sử dụng các trường ở trên. · Đóng gói FOU · Cổng FOU · Phiên bản IKE · Đã nhập vào biểu mẫu. Không có gì được lưu cho đến khi bạn xác nhận. · Tệp đó trống. · Các khóa mà biểu mẫu đường hầm không có trường, bị bỏ qua: · Không có trong tệp nên giá trị được lưu trữ được giữ nguyên: · Không phải cấu hình WireGuard: dự kiến ​​một phần hoặc cặp khóa = giá trị trực tuyến · Không phải cấu hình WireGuard: nó không mang [Giao diện] PrivateKey cũng như [Peer] PublicKey. · Không thể đọc được tệp đó. · Bỏ qua kiểm tra chứng chỉ · IPsec · IPsec ID cục bộ · Chìa khóa là công tắc: để trống đối với đường hầm đơn giản không có IPsec. · IPsec ID từ xa · Để trống để giữ bí mật đã lưu · Keepalive (giây) · Khóa máy khách · Đường dẫn khóa máy khách · Mật khẩu khóa máy khách · Địa chỉ cục bộ · ID cục bộ · Mã hóa MPPE · PPTP không có MPPE là đường hầm văn bản rõ ràng. Đây cũng là cài đặt duy nhất mà PAP hoặc CHAP hoạt động vì khóa MPPE đến từ trao đổi MS-CHAP. · Bản dựng này không có trình điều khiển cho nó. · Tắt DTLS (chỉ TLS) · Giao thức máy khách · Mật khẩu · Địa chỉ đường hầm ngang hàng · Khóa công khai ngang hàng · Cổng · Khóa chia sẻ trước · Khóa cá nhân · Hồ sơ OpenVPN (.ovpn) · Giao vận · Ủy quyền HTTP · Yêu cầu chứng chỉ máy chủ EKU · Bộ chọn lưu lượng truy cập từ xa · Địa chỉ máy chủ · Mã chứng chỉ máy chủ · ID máy chủ dự kiến · Ủy quyền SOCKS5 · Quay số máy chủ VPN thông qua proxy này. Chỉ kết nối bên ngoài được ủy quyền; địa chỉ thoát vẫn là của VPN. Hồ sơ UDP cần có proxy để cho phép UDP ASSOCIATE - nếu không, hãy sử dụng hồ sơ TCP của nhà cung cấp. · Mật khẩu proxy · Cổng proxy · Tên người dùng proxy · Khóa tls-auth · Khóa tls-crypt · Chứng chỉ từ tệp · Bí mật TOTP · Địa chỉ đường hầm · Lên · Tên người dùng · Sẽ bị xóa khi bạn lưu · Chắc chắn

</details>

<a id="panel-template-101"></a>
<details>
<summary>modals/xray_reverse_modal.html</summary>

[web/html/modals/xray_reverse_modal.html](web/html/modals/xray_reverse_modal.html)

Đóng · Cầu · Miền · Kết nối · Cổng thông tin · Thẻ · Loại · Vào · Ra · Chắc chắn

</details>

<a id="panel-template-102"></a>
<details>
<summary>modals/xray_rule_modal.html</summary>

[web/html/modals/xray_rule_modal.html](web/html/modals/xray_rule_modal.html)

Đóng · người dùng · Mạng · Cổng · Tên · Giá trị · Thuộc tính · Thẻ cân bằng · ví dụ: địa chỉ email · Thẻ gửi đến · Thẻ đi · IP nguồn · Cổng nguồn · Tuyến đường VLESS · Không thể sử dụng balancerTag và outboundTag cùng một lúc. Nếu sử dụng cùng lúc thì chỉ outboundTag mới hoạt động. · Miền · Các mục được phân tách bằng dấu phẩy · Giao thức · Chắc chắn

</details>

<a id="panel-template-103"></a>
<details>
<summary>nodes.html</summary>

[web/html/nodes.html](web/html/nodes.html)

Hủy bỏ · Xác nhận · Xóa · Chỉnh sửa · Kích hoạt · Đã ghi đè · Lưu phần ghi đè này, ghi lại tệp và khởi động lại lõi ngay bây giờ? · Cần khởi động lại để hoàn tất thiết lập · Hạt nhân này không gửi các mô-đun PPP/L2TP mà L2TP và PPTP cần. Thiết lập đã cài đặt một kernel thực hiện và đặt nó làm mặc định khởi động. Linux chỉ tải các mô-đun hoàn toàn mới từ lần khởi động mới, vì vậy cần phải khởi động lại một lần để hoàn tất. · Hiển thị nhật ký bước · Thêm nút · Miền công cộng hoặc IP của nút · Cập nhật tác nhân nút để bật kiểm soát thời gian chạy và chỉnh sửa cấu hình. · Thay đổi được áp dụng cho nút đã chọn. Ghi đè toàn bộ tệp thay thế cấu hình được tạo tự động; khi thêm người dùng, có thể cần khôi phục cấu hình mặc định. Dừng dịch vụ VPN vẫn giữ kết nối của tác nhân quản lý. · Cấu hình lõi · Đã sao chép lệnh · Sao chép lệnh · Chỉ chọn các lõi cần thiết trên nút này. Xray được cài đặt làm phần phụ thuộc định tuyến/kế toán khi lõi VPN cần. Các gói kernel cần thiết có thể cần truy cập mạng. · Quản lý lõi · Xóa nút này? Trước tiên hãy loại bỏ các đường dẫn đến của nó. · Không có nút nào được kết nối · Lỗi · Thêm một nút, chạy lệnh cài đặt của nó trên máy chủ từ xa, sau đó cài đặt các lõi cần thiết tại đây. Chỉ định các lệnh gửi đến cho nút đó và thêm chúng vào cùng một tài khoản khách hàng. · Mở bảng điều khiển trung tâm bằng HTTPS trước khi kết nối các nút. Để có chứng chỉ riêng, hãy sử dụng tùy chọn tệp CA của trình cài đặt. · Đã cài đặt, không có hoạt động gửi đến · Lệnh cài đặt nút · Cài đặt thất bại · Cài đặt các lõi đã chọn · Lõi đã cài đặt · Đang cài đặt · Tên địa điểm · Đức / Frankfurt · Chưa có tệp gửi đến hoặc tệp cấu hình nào tồn tại cho lõi này. Tạo một thư đến đầu tiên. · Chưa cài đặt · Đã ngắt kết nối/tắt · Đã kết nối · Chạy lệnh này với quyền root trên máy chủ từ xa. Mã ghép nối sử dụng một lần sẽ hết hạn sau 15 phút. Không có lõi VPN nào được cài đặt cho đến khi bạn yêu cầu một lõi ở đây. · Đang chờ nút nhận yêu cầu · Phần phụ thuộc kernel yêu cầu khởi động lại thủ công trên nút này. · Kết nối lại · Khởi động lại · Đang chạy · Lưu và áp dụng · Chọn tất cả · Chọn và sao chép lệnh · Các phần phụ thuộc được chia sẻ có thể phục vụ các lõi khác. Dừng các lõi phụ thuộc trước khi dừng phần phụ thuộc được chia sẻ; loại bỏ các lõi phụ thuộc trước khi loại bỏ Xray. RADIUS và SSH được tích hợp vào tác nhân: việc xóa sẽ vô hiệu hóa tính năng của chúng. · Bắt đầu · Dừng lại · Đã dừng · Nút và vị trí · Gỡ cài đặt lõi · Loại bỏ lõi này? Thông tin gửi đến, người dùng và bộ đếm của nó sẽ được giữ nguyên; các kết nối VPN bị ảnh hưởng sẽ dừng lại. · Đặt lại

</details>

<a id="panel-template-104"></a>
<details>
<summary>resellers.html</summary>

[web/html/resellers.html](web/html/resellers.html)

Hủy bỏ · Đóng · Xác nhận · Xóa · Đã tắt · Chỉnh sửa · Đã kích hoạt · Đang tải · Không có dữ liệu. · Đang chờ thiết lập · Yêu cầu xác thực hai yếu tố · Chuyển tài khoản này và khách hàng của tài khoản vào thùng rác? Cấu hình, hạn mức và thời hạn sẽ được lưu. · Xác thực hai yếu tố · Nhóm · Tài khoản · Thêm đại lý · Cho phép Trạng thái hệ thống · Quản lý Tổng quan · Khả dụng · Xóa đại lý · Xóa đại lý và xóa tài khoản của đại lý · Xóa đại lý này? Hành động này không thể hoàn tác. · (các) tài khoản sẽ bị ảnh hưởng. Chọn phải làm gì với chúng: · Xóa đại lý, giữ tài khoản · Các tài khoản tiếp tục hoạt động và chuyển sang quản trị viên. Họ ngừng tính vào số dư của người bán lại. · Chỉnh sửa đại lý · Nạp thêm · Số lượng (GB) · Thêm GB vào số dư của đại lý này. Lượng thêm vào đi thẳng vào phần lưu lượng họ có thể bán. · Nạp số dư lưu lượng · Đại lý · Không giới hạn · Đã dùng · Tên người dùng · Thêm vai trò · Xóa vai trò không sử dụng này? · Chưa có vai trò nào. Thêm một vai trò đầu tiên. · Vai trò đại lý

</details>

<a id="panel-template-105"></a>
<details>
<summary>security.html</summary>

[web/html/security.html](web/html/security.html)

Đã tắt · Chỉnh sửa · Đã kích hoạt · Yêu cầu xác thực hai yếu tố · Quản trị viên yêu cầu xác thực hai yếu tố. Hãy thiết lập trước khi dùng bảng điều khiển. Không thể tắt khi yêu cầu này còn hiệu lực. · Mở Telegram và xác nhận kết nối · Ngắt kết nối · Tạo liên kết Telegram · Chưa kết nối · Telegram · Bảo mật tài khoản · Sao chép liên kết kết nối · Đã lưu cấu hình · Bot Telegram · Mật khẩu hiện tại · Mật khẩu mới · Xác thực hai yếu tố · Thêm một lớp bảo mật bổ sung để tăng cường an toàn. · Tắt xác thực hai yếu tố · Nhập mã từ ứng dụng để xóa xác thực hai yếu tố. · Bật xác thực hai yếu tố · Quảng cáo thương hiệu · Tên thương hiệu · Liên hệ hỗ trợ · Lưu · 🔄 Cập Nhật · Mã

</details>

<a id="panel-template-106"></a>
<details>
<summary>settings/panel/general.html</summary>

[web/html/settings/panel/general.html](web/html/settings/panel/general.html)

Tự động tạo khách hàng · Tự động xóa khách hàng · Được phân tách bằng dấu phẩy; mặc định: đúng,1,có,bật · chuỗi giống như cron, ví dụ: @every 1m · Thời hạn mặc định (ngày) · Giới hạn mặc định IP · Tổng mặc định (GB) · Kích hoạt đồng bộ hóa LDAP · Bật khi thuộc tính có nghĩa là bị tắt (ví dụ: shadowInactive) · Thuộc tính cờ chung (tùy chọn) · Nếu được đặt, sẽ ghi đè cờ VLESS; ví dụ. shadowInactive · Thẻ gửi đến · Cờ đảo ngược · Máy chủ LDAP · Cổng LDAP · Không tìm thấy đường vào nào. Vui lòng tạo một cái trong Inbounds. · Chọn nội bộ để quản lý (tự động tạo/delete) · Lịch đồng bộ hóa · Giá trị trung thực · Sử dụng TLS (LDAPS) · Thuộc tính người dùng (tên người dùng/email) · Bộ lọc người dùng · Thuộc tính cờ VLESS · Tên thương hiệu · Hiển thị ở trang đăng nhập, bảng điều khiển và tiêu đề trình duyệt. Để trống để dùng tên mặc định. · Chứng chỉ · Ngày và giờ · Kiểu lịch · Tác vụ chạy theo lịch trình sẽ chạy theo kiểu lịch này. · Ngưỡng hết hạn cho thông báo · Nhận thông báo về việc hết hạn tài khoản trước ngưỡng này (đơn vị: ngày) · Lưu lượng bên ngoài · Thông báo giao thông bên ngoài · Thông báo cho API bên ngoài về mọi cập nhật lưu lượng truy cập. · URI thông báo lưu lượng truy cập bên ngoài · Cập nhật lưu lượng truy cập được gửi tới URI này. · Ngôn ngữ · Thông báo · Kích thước phân trang · Xác định kích thước trang cho bảng gửi đến. Đặt 0 để tắt · Tên miền của nghe bảng điều khiển · Mặc định để trống để nghe tất cả các tên miền và IP · IP Nghe của bảng điều khiển · Mặc định để trống để nghe tất cả các IP. · Cổng bảng điều khiển · Cổng được sử dụng để kết nối với bảng điều khiển này · Đường dẫn gốc URL bảng điều khiển · Phải bắt đầu và kết thúc bằng '/' · Đường dẫn file khóa của chứng chỉ bảng điều khiển · Điền vào đường dẫn đầy đủ (bắt đầu từ '/') · Đường dẫn file chứng chỉ bảng điều khiển · Ghi chú mô hình và ký tự phân tách · Nhận xét mẫu · Thời gian tối đa của phiên · Thời gian của phiên đăng nhập (đơn vị: phút) · Múi giờ · Các tác vụ được lên lịch chạy theo thời gian trong múi giờ này. · Ngưỡng lưu lượng cho thông báo · Nhận thông báo về việc cạn kiệt lưu lượng trước khi đạt đến ngưỡng này (đơn vị: GB) · Cấu hình Chung · Mật khẩu

</details>

<a id="panel-template-107"></a>
<details>
<summary>settings/panel/security.html</summary>

[web/html/settings/panel/security.html](web/html/settings/panel/security.html)

Xác nhận · Mật khẩu hiện tại · Mật khẩu mới · Tên người dùng mới · Tên người dùng hiện tại · Thông tin đăng nhập quản trị viên · Xác thực hai yếu tố · Bật 2FA · Thêm một lớp bảo mật bổ sung để tăng cường an toàn.

</details>

<a id="panel-template-108"></a>
<details>
<summary>settings/panel/service.html</summary>

[web/html/settings/panel/service.html](web/html/settings/panel/service.html)

Đang chạy · Đã dừng · Áp dụng · Tự động làm mới · Bắt đầu khi khởi động · Kích hoạt dịch vụ để bảng điều khiển tự động khởi động sau khi khởi động lại. · đã cài đặt · Trạng thái dịch vụ · Đầu ra trực tiếp trạng thái systemctl và nhật ký của thiết bị. · Tải mặc định · Tên dịch vụ · Tên đơn vị systemd cho bảng điều khiển (không có .service). Mặc định: vpn-ui. · Chưa có trạng thái. · Máy chủ này không có systemctl (không phải hệ thống systemd) nên không thể quản lý dịch vụ tại đây. · khi khởi động · Chạy ngay · Bắt đầu dịch vụ ngay lập tức. Nếu bảng điều khiển hiện đang chạy thủ công trên cùng một cổng, trước tiên hãy dừng phiên bản đó (hoặc khởi động lại) để dịch vụ có thể tiếp quản. · Trạng thái · Trạng thái hiện tại của thiết bị. · Tệp đơn vị dịch vụ · Đơn vị systemd được ghi vào /etc/systemd/system/&lt;name&gt;.service. Chỉnh sửa nếu bạn cần tùy chọn tùy chỉnh, sau đó Áp dụng. · Dịch vụ hệ thống

</details>

<a id="panel-template-109"></a>
<details>
<summary>settings/panel/ssl.html</summary>

[web/html/settings/panel/ssl.html](web/html/settings/panel/ssl.html)

Hủy bỏ · Các dịch vụ này chỉ đọc chứng chỉ lúc khởi động nên chỉ nhận chứng chỉ mới khi khởi động lại. Nếu để tắt, chúng vẫn phục vụ chứng chỉ cũ cho tới lần tự khởi động lại kế tiếp. · Trước khi dùng một lượt thử · Token API Cloudflare · Cần quyền Zone:DNS:Edit trên vùng này cùng với Zone:Zone:Read. Token được truyền cho acme.sh qua biến môi trường, không bao giờ lưu vào thiết lập và không bao giờ trả về trang này. · (chỉ chứng chỉ cuối, thiếu bên cấp) · Tự động gia hạn · Nơi cấp · Thời hạn còn lại · Tên · Biệt danh · Sao chép · Xóa chứng chỉ này · Được quản lý bên ngoài bảng điều khiển này · Lấy SSL · Nhập địa chỉ mà mọi người dùng để truy cập máy chủ này. Chúng tôi tự xác định cách chứng minh địa chỉ đó là của bạn và báo cho bạn trước khi liên hệ Let's Encrypt. · Mặc định · Loại khóa mà chứng chỉ kế tiếp sẽ mang. Nó được ấn định lúc cấp chứng chỉ và sau đó không thể đổi nếu không lấy một chứng chỉ mới. · Khóa riêng không khớp với chứng chỉ này · Việc gia hạn giữ nguyên thuật toán mà chứng chỉ đã được cấp, nên mục này chỉ ảnh hưởng tới chứng chỉ mới. · Nhãn riêng của bạn cho chứng chỉ này. Nó hiển thị bên cạnh các tên mà chứng chỉ bao gồm, chứ không bao giờ thay cho chúng. · Máy chủ này được truy cập bằng HTTP thường nên trình duyệt sẽ cảnh báo. Nhập địa chỉ dùng để truy cập nó và chúng tôi sẽ lấy một chứng chỉ miễn phí từ Let's Encrypt. · Chưa có chứng chỉ · Gia hạn · Tự ký · Chứng chỉ môi trường thử, không client nào tin cậy · Bảng điều khiển · Đăng ký · Nó chỉ bao được một cấp: app.example.com được bao gồm, còn api.app.example.com thì không. · Chứng chỉ wildcard chỉ có thể chứng minh qua bản ghi DNS nên cần token API Cloudflare. Không có cách nào làm qua cổng 80. · Về chứng chỉ wildcard · Token cần quyền Zone:DNS:Edit trên vùng này cùng với Zone:Zone:Read, và vùng đó phải đang hoạt động trong Cloudflare, tức là nameserver của nó trỏ về đó.

</details>

<a id="panel-template-110"></a>
<details>
<summary>settings/panel/subscription/general.html</summary>

[web/html/settings/panel/subscription/general.html](web/html/settings/panel/subscription/general.html)

Đăng ký Clash / Mihomo · Cho phép đăng ký Clash và Mihomo YAML trực tiếp. · Đăng ký JSON · Chứng chỉ · Thông tin · Khoảng thời gian · Thông báo · Văn bản thông báo hiển thị trong ứng dụng VPN · Đường dẫn file chứng chỉ gói đăng ký · Điền vào đường dẫn đầy đủ (bắt đầu với '/') · Tên miền con · Mặc định để trống để nghe tất cả các tên miền và IP · Bật dịch vụ · Tính năng gói đăng ký với cấu hình riêng · Bật định tuyến · Cài đặt toàn cục để bật định tuyến trong ứng dụng khách VPN. (Chỉ dành cho Happ) · Mã hóa cấu hình · Mã hóa các cấu hình được trả về trong gói đăng ký · Bật/Tắt điểm cuối đăng ký JSON độc lập. · Đường dẫn file khóa của chứng chỉ gói đăng ký · Listening IP · Mặc định để trống để nghe tất cả các IP · Đường dẫn gốc URL gói đăng ký · Phải bắt đầu và kết thúc bằng '/' · Cổng gói đăng ký · Số cổng dịch vụ đăng ký phải chưa được sử dụng trên máy chủ · URL Hồ sơ · Liên kết đến trang web của bạn hiển thị trong ứng dụng VPN · Quy tắc định tuyến · Quy tắc định tuyến toàn cầu cho client VPN. (Chỉ dành cho Happ) · Hiển thị thông tin sử dụng · Hiển thị lưu lượng truy cập còn lại và ngày sau tên cấu hình · URL Hỗ trợ · Liên kết hỗ trợ kỹ thuật hiển thị trong ứng dụng VPN · Tiêu đề Đăng ký · Tiêu đề hiển thị trong ứng dụng VPN · URI proxy trung gian · Thay đổi URI cơ sở của URL gói đăng ký để sử dụng cho proxy trung gian · Khoảng thời gian cập nhật gói đăng ký · Số giờ giữa các cập nhật trong ứng dụng khách · Mẫu Nâng cao · Mẫu Cơ bản · Cấu hình Chung

</details>

<a id="panel-template-111"></a>
<details>
<summary>settings/panel/subscription/json.html</summary>

[web/html/settings/panel/subscription/json.html](web/html/settings/panel/subscription/json.html)

Loại · Khoảng thời gian · Thêm tiếng ồn · Đồng thời · Độ trễ (ms) · Chiều dài · Tiếng ồn · Gói · Xóa · đồng thời xudp · Kết nối trực tiếp · Trực tiếp thiết lập kết nối với tên miền hoặc dải IP của một quốc gia cụ thể. · Sự phân mảnh · Kích hoạt phân mảnh cho gói TLS hello · Cài đặt phân mảnh · Mux · Truyền nhiều luồng dữ liệu độc lập trong luồng dữ liệu đã thiết lập. · Mux Cài đặt · Bật Noises. · Đường dẫn gốc URL gói đăng ký · Phải bắt đầu và kết thúc bằng '/' · URI proxy trung gian · Thay đổi URI cơ sở của URL gói đăng ký để sử dụng cho proxy trung gian · Tên Miền Trực Tiếp · IP Trực Tiếp · Cấu hình Chung

</details>

<a id="panel-template-112"></a>
<details>
<summary>settings/panel/subscription/subpage.html</summary>

[web/html/settings/panel/subscription/subpage.html](web/html/settings/panel/subscription/subpage.html)

Sao chép · Đang giảm tốc độ · Tải xuống sau ngưỡng · Chưa đạt ngưỡng · Ngưỡng lưu lượng · Sử dụng hợp lý · Tải lên sau ngưỡng · Máy chủ · Lần online gần nhất · Cài đặt bảng điều khiển · Tải ứng dụng cho gói đăng ký · Thông tin xác thực · Thông tin kết nối VPN gốc · Tự động gia hạn · Giới hạn tự động gia hạn · Số lần đã gia hạn · Thời hạn gói (ngày) · Cổng · Ngôn ngữ · Gói đăng ký · Mật khẩu · Còn lại · Hoạt động · Tệp cấu hình · Đã tải xuống · Hết hạn · Không hoạt động · Không hết hạn · Trạng thái · ID đăng ký · Thông tin đăng ký · Tổng hạn mức · Không giới hạn · Đã tải lên · Sử dụng · Tên người dùng

</details>

<a id="panel-template-113"></a>
<details>
<summary>settings/panel/telegram.html</summary>

[web/html/settings/panel/telegram.html](web/html/settings/panel/telegram.html)

Báo cáo gửi tin nhắn · Tạo liên kết Telegram · Gửi tin nhắn hàng loạt · Gửi tin nhắn riêng lẻ · Quyền · Thông báo · Proxy và máy chủ · Máy chủ API Telegram · Máy chủ API Telegram để sử dụng. Để trống để sử dụng máy chủ mặc định. · Bật Bot Telegram · Kết nối với các tính năng của bảng điều khiển này thông qua bot Telegram · Ngôn ngữ của Bot Telegram · Chat ID Telegram của quản trị viên · Nhiều Chat ID phân tách bằng dấu phẩy. Sử dụng @userinfobot hoặc sử dụng lệnh '/id' trong bot để lấy Chat ID của bạn. · Thời gian thông báo của bot Telegram · Sử dụng định dạng thời gian Crontab. · Kết nối đi của Xray · Socks5 Proxy · Kết nối với Telegram qua proxy SOCKS5 hoặc kết nối đi đã chọn của Xray. Khởi động lại bảng điều khiển sau khi lưu. · Cài đặt crontab nâng cao · Hằng ngày lúc 00:00 · Đặt giờ hằng ngày (múi giờ bảng điều khiển) · Mỗi giờ · Ngày 1 hằng tháng lúc 00:00 · Mỗi 6 giờ · Mỗi 12 giờ · Mỗi Chủ nhật lúc 00:00 · Token Telegram · Bạn phải nhận token từ quản lý bot Telegram @botfather · Quảng cáo thương hiệu · Tên thương hiệu · Cảnh báo thời hạn còn lại (ngày) · Sao lưu Cơ sở dữ liệu · Bao gồm tệp sao lưu cơ sở dữ liệu với thông báo báo cáo. · Ngưỡng cảnh báo tỷ lệ CPU · Nhận thông báo nếu tỷ lệ sử dụng CPU vượt quá ngưỡng này (đơn vị: %) · Thông báo Đăng nhập · Hiển thị tên người dùng, địa chỉ IP và thời gian khi ai đó cố gắng đăng nhập vào bảng điều khiển của bạn. · Cảnh báo dung lượng còn lại (GB) · Liên hệ hỗ trợ · Tên người dùng Telegram để khách hàng liên hệ. Để trống để ẩn trong tin nhắn. · Cấu hình Chung

</details>

<a id="panel-template-114"></a>
<details>
<summary>settings/xray/advanced.html</summary>

[web/html/settings/xray/advanced.html](web/html/settings/xray/advanced.html)

Đầu vào · Đầu ra · Quy tắc định tuyến · Mẫu Cấu hình Xray · Tạo tệp cấu hình Xray cuối cùng dựa trên mẫu này. · Tất cả · Cấu hình cuối cùng của nút · Cấu hình đang chạy, gồm các kết nối vào của nút, chỉ cho phép đọc. Chỉnh sửa thiết lập qua mẫu và biểu mẫu kết nối vào. · Tệp đang chạy không có sẵn hoặc vượt giới hạn hiển thị. Cập nhật tác nhân nút và tải lại sau khi Xray khởi động.

</details>

<a id="panel-template-115"></a>
<details>
<summary>settings/xray/balancers.html</summary>

[web/html/settings/xray/balancers.html](web/html/settings/xray/balancers.html)

Xác nhận · Xóa · Chỉnh sửa · Không có bộ cân bằng tải nào được thêm. · Đài thiên văn bùng nổ · Tải ít nhất · Ping ít nhất · đài quan sát · Ngẫu nhiên · Vòng Robin · Thêm cân bằng · Chuyển đổi dự phòng · Chuyển đổi dự phòng cổng · Đặt lại

</details>

<a id="panel-template-116"></a>
<details>
<summary>settings/xray/basics.html</summary>

[web/html/settings/xray/basics.html](web/html/settings/xray/basics.html)

trống · Đặt lại cấu hình mặc định · Cấu hình Chiến lược cho Giao thức Freedom · Đặt chiến lược đầu ra của mạng trong Giao thức Freedom. · Cấu hình Chiến lược Định tuyến Tên miền · Đặt chiến lược định tuyến tổng thể cho việc giải quyết DNS. · Cấu hình sử dụng BitTorrent · Nhật ký truy cập · Đường dẫn tệp cho nhật ký truy cập. Nhật ký truy cập bị vô hiệu hóa có giá trị đặc biệt 'không' · Định tuyến Cơ bản · Những tùy chọn này sẽ ngăn người dùng kết nối đến các giao thức và trang web cụ thể. · Các tùy chọn này sẽ chặn lưu lượng truy cập dựa trên quốc gia được yêu cầu cụ thể. · Chặn Tên Miền · Chặn IP · Kết nối trực tiếp đảm bảo rằng lưu lượng truy cập cụ thể không được định tuyến qua máy chủ khác. · Tên Miền Trực Tiếp · IP Trực Tiếp · Nhật ký DNS · Có bật nhật ký truy vấn DNS không · Nhật ký lỗi · Đường dẫn tệp cho nhật ký lỗi. Nhật ký lỗi bị vô hiệu hóa có giá trị đặc biệt 'không' · Cấu hình Chung · Những tùy chọn này sẽ cung cấp điều chỉnh tổng quát. · Định tuyến IPv4 · Những tùy chọn này sẽ chỉ định kết nối đến các tên miền mục tiêu qua IPv4. · Nhật ký · Nhật ký có thể ảnh hưởng đến hiệu suất máy chủ của bạn. Bạn chỉ nên kích hoạt nó một cách khôn ngoan trong trường hợp bạn cần · Mức đăng nhập · Cấp độ nhật ký cho nhật ký lỗi, cho biết thông tin cần được ghi lại. · Ẩn Địa Chỉ · Mặt nạ địa chỉ IP, khi được bật, sẽ tự động thay thế địa chỉ IP xuất hiện trong nhật ký. · Định tuyến NordVPN · NordVPN · URL kiểm tra outbound · URL dùng khi kiểm tra kết nối outbound · Thống kê · Thống kê tải xuống đầu vào · Kích hoạt thu thập thống kê cho lưu lượng tải xuống của tất cả các proxy đầu vào. · Thống kê tải lên đầu vào · Kích hoạt thu thập thống kê cho lưu lượng tải lên của tất cả các proxy đầu vào. · Thống kê tải xuống đầu ra · Kích hoạt thu thập thống kê cho lưu lượng tải xuống của tất cả các proxy đầu ra. · Bị khóa vì đường hầm VPN đi ra đã hoạt động: các đường hầm cần các bộ đếm này, do đó bảng điều khiển kích hoạt cả hai trong cấu hình mà nó xây dựng. Các bộ đếm có tính toàn cầu, do đó, 'trực tiếp' và mọi lệnh gửi đi viết tay cũng được tính. Xóa các đường hầm để lấy lại cài đặt này. · Thống kê tải lên đầu ra · Kích hoạt thu thập thống kê cho lưu lượng tải lên của tất cả các proxy đầu ra. · Định tuyến WARP · Cảnh báo: Trước khi sử dụng những tùy chọn này, hãy cài đặt WARP ở chế độ proxy socks5 trên máy chủ của bạn bằng cách làm theo các bước trên GitHub của bảng điều khiển. WARP sẽ định tuyến lưu lượng đến các trang web qua máy chủ Cloudflare.

</details>

<a id="panel-template-117"></a>
<details>
<summary>settings/xray/dns.html</summary>

[web/html/settings/xray/dns.html](web/html/settings/xray/dns.html)

Xác nhận · Xóa · Chỉnh sửa · Không có máy chủ DNS nào được thêm. · Không có máy chủ Fake DNS nào được thêm. · Thêm máy chủ · IP khách hàng · Được sử dụng để thông báo cho máy chủ về vị trí IP được chỉ định trong các truy vấn DNS · Tắt bộ nhớ đệm · Tắt bộ nhớ đệm DNS · Tắt Fallback · Tắt các truy vấn DNS Fallback · Tắt Fallback Nếu Khớp · Tắt các truy vấn DNS Fallback khi danh sách tên miền khớp của máy chủ DNS được kích hoạt · Kích hoạt DNS · Kích hoạt máy chủ DNS tích hợp · Bật Truy vấn Song song · Bật truy vấn DNS song song đến nhiều máy chủ để phân giải nhanh hơn · Chiến lược truy vấn · Chiến lược tổng thể để phân giải tên miền · Thẻ gửi đến DNS · Thẻ này sẽ có sẵn dưới dạng thẻ Gửi đến trong quy tắc định tuyến. · Sử dụng Hosts hệ thống · Sử dụng file hosts từ hệ thống đã cài đặt · Thêm DNS giả · Cấu hình Chung · Đặt lại

</details>

<a id="panel-template-118"></a>
<details>
<summary>settings/xray/outbounds.html</summary>

[web/html/settings/xray/outbounds.html](web/html/settings/xray/outbounds.html)

Hủy bỏ · Xác nhận · Xóa · Chỉnh sửa · Thất bại · Đặt lại lưu lượng · Xác nhận đặt lại lưu lượng? · Đầu ra · Thêm thư đi · NordVPN · Kiểm tra · Không có số liệu lưu lượng truy cập nào cho lượt đi này: các nút Thống kê tải lên và tải xuống đi trên tab Cơ bản đều tắt, do đó lõi hoàn toàn không tính byte đi. Đây không phải là phép đo bằng 0. · Xuống · Lên · Đầu tiên · Đặt lại

</details>

<a id="panel-template-119"></a>
<details>
<summary>settings/xray/reverse.html</summary>

[web/html/settings/xray/reverse.html](web/html/settings/xray/reverse.html)

Xác nhận · Xóa · Chỉnh sửa · Không có proxy ngược nào được thêm. · Thêm đảo ngược · Đặt lại

</details>

<a id="panel-template-120"></a>
<details>
<summary>settings/xray/routing.html</summary>

[web/html/settings/xray/routing.html](web/html/settings/xray/routing.html)

Xóa · Chỉnh sửa · Mạng · Cổng · Thẻ cân bằng · Nguồn IP · Cổng nguồn · Tuyến đường VLESS · Miền · Thêm quy tắc · Xuống · Đầu tiên · Cuối cùng · Lên · Giao thức

</details>

<a id="panel-template-121"></a>
<details>
<summary>settings.html</summary>

[web/html/settings.html](web/html/settings.html)

Hủy bỏ · Đã sao chép · Đang tải · Cài đặt bảng điều khiển · Ẩn nhật ký bước · Hiển thị nhật ký bước · Bot Telegram · Mọi thay đổi được thực hiện ở đây cần phải được lưu. Vui lòng khởi động lại bảng điều khiển để áp dụng các thay đổi. · Bảng điều khiển · Khởi động lại bảng điều khiển · Bạn có chắc chắn muốn khởi động lại bảng điều khiển? Nhấn OK để khởi động lại sau 3 giây. Nếu bạn không thể truy cập bảng điều khiển sau khi khởi động lại, vui lòng xem thông tin nhật ký của bảng điều khiển trên máy chủ. · Lưu · Nhập mã từ ứng dụng để thay đổi thông tin xác thực quản trị viên. · Thay đổi thông tin xác thực · Tắt xác thực hai yếu tố · Nhập mã từ ứng dụng để xóa xác thực hai yếu tố. · Bật xác thực hai yếu tố · Bảo mật · Dịch vụ hệ thống · Khởi động lại luôn, ngắt mọi người đang dùng: · +{n} tên khác · Tiến trình · Xóa chứng chỉ {name} và mọi phiên bản lưu dưới nó? Không thể hoàn tác. · Xóa nó cùng mọi phiên bản đã lưu. Bị từ chối khi vẫn còn thứ gì đang dùng. · Đã hết hạn · Lấy SSL · Hết hạn sau {days} ngày · Hết hạn hôm nay · Hết hạn vào ngày mai · Còn hiệu lực {days} ngày nữa · Let's Encrypt chỉ cho phép 5 chứng chỉ mỗi 7 ngày cho đúng bộ tên này, và một lượt thử thất bại cũng bị tính. · Nhỏ hơn và nhanh hơn RSA. Mọi client hiện nay đều xử lý được; các client rất cũ thì có thể không. · Đường cong lớn hơn P-256. Chậm hơn và ít client hỗ trợ hơn. · Hoạt động được với mọi thứ, kể cả các client Windows cũ dùng SSTP và IKEv2. Hãy chọn cái này trừ khi bạn có lý do khác. · Tương thích y hệt RSA 2048, nhưng bắt tay chậm hơn và hiện nay không mang lại lợi ích an toàn thực tế nào. · Thuật toán khóa · Diễn biến · Tên máy chủ hoặc địa chỉ IP · Thêm biệt danh · Đổi biệt danh · Bất cứ điều gì giúp bạn nhận ra nó · Biệt danh · Gia hạn · Việc gia hạn được phối hợp với Let's Encrypt và được miễn mọi giới hạn, nên không tốn gì cả. · Gia hạn ngay · Chứng chỉ được thay bằng chính phương thức đã cấp lần đầu, nên không có gì phải chọn lại. · Xong · Không thành công · Đang lấy chứng chỉ cho bạn · Đang gia hạn chứng chỉ của bạn · Xem nhật ký · Chưa có gì được ghi vào nhật ký · Đang chuẩn bị trình lấy chứng chỉ · Đang kiểm tra số chứng chỉ còn lại trong tuần · Đang kiểm tra token Cloudflare · Đang kiểm tra đồng hồ của máy chủ này · Đang xin chứng chỉ từ Let's Encrypt · Đang kiểm tra những thứ máy chủ này cần · Đang xem chứng chỉ bạn đang có · Đang kiểm tra các lượt thử gần đây · Đang ghi chứng chỉ xuống đĩa · Đang kiểm tra cổng 80 có trống · Đang kiểm tra {name} có trỏ về máy chủ này · Đang kiểm tra các tên bạn yêu cầu · Đăng ký · Chứng chỉ mới đã được đưa vào phục vụ. · Ngừng phục vụ chứng chỉ này trên {target}? · Trình lắng nghe đó sẽ quay về HTTP thường sau lần khởi động lại kế tiếp và trình duyệt sẽ cảnh báo. Hiện tại không có kết nối nào bị ngắt. · Thêm cả {apex} · Bản thân {apex} thì KHÔNG được bao gồm. Wildcard chỉ khớp một nhãn, nên nó bao được app.{apex} chứ không bao được {apex}. · {apex} cũng có trong danh sách, nên cả tên gốc lẫn các tên miền con của nó đều được bao gồm. · Trình quản lý SSL · Gói đăng ký · Một số cài đặt có thể dễ bị tấn công. Đề xuất tăng cường các giao thức bảo mật để ngăn chặn các vi phạm tiềm ẩn. · Cổng mặc định của bảng điều khiển có thể dễ bị tấn công. Vui lòng cấu hình một cổng ngẫu nhiên hoặc cụ thể. · Đường dẫn URI mặc định của bảng điều khiển không an toàn. Vui lòng cấu hình một đường dẫn URI phức tạp. · Bảng điều khiển thiếu kết nối an toàn. Vui lòng cài đặt chứng chỉ TLS để bảo vệ dữ liệu. · Đường dẫn URI JSON mặc định của đăng ký không an toàn. Vui lòng cấu hình một đường dẫn URI phức tạp. · Đường dẫn URI mặc định của đăng ký không an toàn. Vui lòng cấu hình một đường dẫn URI phức tạp. · Cảnh báo an ninh-Tiếng Việt by Ohoang7 · Chắc chắn · Thiết bị tin cậy

</details>

<a id="panel-template-122"></a>
<details>
<summary>xray.html</summary>

[web/html/xray.html](web/html/xray.html)

Đang tải · Cài đặt Xray · Làm mới · Người dùng · Mạng · Cổng · Lưu lượng · (tùy chỉnh) · Đã xảy ra lỗi khi chạy Xray · Quảng cáo Tất cả · IP riêng · Tuyến VLES · Cấu hình lõi · Chưa có tệp gửi đến hoặc tệp cấu hình nào tồn tại cho lõi này. Tạo một thư đến đầu tiên. · Đã ngắt kết nối/tắt · Đang chờ nút nhận yêu cầu · Nút và vị trí · Mọi thay đổi được thực hiện ở đây cần phải được lưu. Vui lòng khởi động lại bảng điều khiển để áp dụng các thay đổi. · Cân bằng · Đầu ra · Quy tắc định tuyến · Mẫu Nâng cao · Thêm cân bằng · Bộ chọn · Chiến lược · Chỉnh sửa cân bằng · Gỡ kết nối này khỏi cổng trước khi xóa. · Thẻ · Mẫu Cơ bản · Thêm máy chủ · Mẫu DNS · Tên miền · Chỉnh sửa máy chủ · Các IP Dự Kiến · Thêm DNS giả · Chỉnh sửa DNS giả · Mạng con nhóm IP · Kích thước bể bơi · Thêm thư đi · Thêm đảo ngược · Địa chỉ · Miền · Chỉnh sửa gửi đi · Chỉnh sửa ngược lại · Đảo ngược · Kiểm tra · Không thể kiểm tra đầu ra · Kiểm tra thất bại · Kết quả kiểm tra · Kiểm tra thành công · Không được tính · Loại · Khởi động lại Xray · Thêm quy tắc · Đích · Chỉnh sửa quy tắc · Vào · Thông tin · Ra · Nguồn · Lưu cài đặt · Giao thức · Không hiển thị lại · Kết nối này không an toàn; Vui lòng không nhập thông tin nhạy cảm cho đến khi TLS được kích hoạt để bảo vệ dữ liệu của Bạn · Cảnh báo an ninh-Tiếng Việt by Ohoang7 · Đã xảy ra lỗi · Chắc chắn

</details>

</details>
