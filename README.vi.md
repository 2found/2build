<h1><picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/2factory-wordmark-dark.svg">
  <img src="assets/2factory-wordmark.svg" alt="2factory" width="272" height="60">
</picture></h1>

[English](README.md) | Tiếng Việt | [中文](README.zh.md) | [日本語](README.ja.md) | [한국어](README.ko.md)

![Xưởng 2factory với các ticket giả định: mỗi chặng là một phòng, mỗi phiên đang chạy là một cục lông đang làm việc, kèm danh sách việc đang chờ bạn.](docs/assets/2factory-floor.png)

**Coding agent viết được code. 2factory giúp nó làm cho xong việc.**

Bạn nói mình muốn gì trong một câu rồi bấm thử prototype. Agent viết code, tự review, sửa lỗi và kiểm thử. Bạn nhận lại thứ dùng thử được ngay, kèm ghi chép đã kiểm tra những gì.

**[Bắt đầu bằng một prompt](#cài-đặt) · [Tài liệu](https://2found.dev/vi/docs/2build/) · [Blog](https://2found.dev/vi/blog/)**

Mã nguồn mở (MIT). Dùng được với **Claude Code, Codex, Antigravity, OMP, Grok** và các coding agent hỗ trợ Claude Code skills.

## Bạn đỡ được gì

| Bây giờ | Khi có 2factory |
|---------|---------------|
| Phải nhắc agent test, review, sửa lỗi hết lần này tới lần khác. | Agent tự đi hết các bước đó. |
| Code viết xong mới biết agent hiểu sai ý. | Bấm thử prototype, sửa ý trước khi viết code. |
| Agent bảo xong thì biết là xong. | Xong là có kèm các kiểm tra đã chạy. Cái nào không chạy được, agent nói rõ cái nào và vì sao. |
| Tắt máy mở lại là mất mạch. | Kế hoạch và tiến độ đã lưu, agent làm tiếp từ chỗ dừng. |

<a id="cài-đặt"></a>

## Bắt đầu bằng một prompt

Dán đoạn này vào coding agent của bạn:

```text
Cài 2factory cho coding agent tôi đang dùng, làm theo
https://raw.githubusercontent.com/2found/2build/main/docs/install.md.
Kiểm tra cả lệnh bbs lẫn các skill đều chạy được. Thiếu gì thì nói rõ thiếu gì,
đừng báo là đã xong. Sau đó cho tôi biết có cần khởi động lại không
và gõ chính xác câu gì để làm việc đầu tiên.
```

Bạn dùng luôn agent và gói đang có, 2factory không đòi tài khoản riêng. Chi phí dùng agent vẫn tính như bình thường.

<details>
<summary>Muốn tự gõ lệnh?</summary>

Trên macOS hoặc Linux có Homebrew:

```bash
brew tap 2found/2build https://github.com/2found/2build
brew install 2found/2build/bbs
bbs install
```

Cài xong thì khởi động lại agent. [Grok và các agent khác](docs/install.md#grok-and-other-compatible-agents), máy [không có Homebrew](docs/install.md#release-archives-macos-or-linux) và Windows (qua WSL) nằm trong [hướng dẫn cài đặt](docs/install.md) (tiếng Anh).

</details>

<a id="autopilot-một-ticket"></a>

## Việc đầu tiên

Mở project trong agent rồi gõ điều bạn muốn, nói bình thường là được:

```text
/bbs:autopilot "Cho khách lưu lại một lần tìm kiếm để lần sau tìm lại"
```

1. **Bạn xem trước.** Agent đưa kế hoạch và, nếu việc có giao diện, một prototype bấm được. Với màn hình nhỏ, mục tiêu là khoảng năm phút; nhanh chậm còn tùy việc và model.
2. **Bạn duyệt hoặc nói chỗ cần sửa.** Chưa duyệt thì chưa build.
3. **Agent làm phần còn lại.** Viết code, review, sửa lỗi rồi kiểm thử.
4. **Bạn dùng thử.** Thay đổi nằm trong project nhưng chưa commit, giữ hay bỏ là do bạn. Chưa có gì bị push hay đưa lên mạng.

Lần đầu nên chọn một việc nhỏ, trong project đã có test hoặc có cách kiểm tra kết quả.

<details>
<summary>Dùng Codex, OMP hoặc agent khác</summary>

| Agent | Gõ |
|-------|-----|
| Claude Code, Grok | `/bbs:autopilot "…"` |
| Codex | `$bbs:autopilot "…"` |
| OMP | `/autopilot "…"` |
| Antigravity và agent khác | Nhờ nó dùng skill `autopilot` đã cài cho việc của bạn |

Vài tùy chọn hay dùng: `--stop-after=plan` dừng khi có kế hoạch. `--auto` không hỏi gì: agent tự duyệt kế hoạch rồi làm tới khi xong hoặc bị chặn. Khởi động lại agent thì đưa ticket ID trong tin nhắn cuối để làm tiếp.

</details>

## Xem xưởng đang làm gì

```bash
bbs dashboard
```

Trang đầu vẽ công việc thành một nhà xưởng. Mỗi chặng trong quy trình là một phòng, mỗi phiên agent đang chạy là một cục lông đang làm việc, mỗi ticket là một kiện hàng. Việc đang chờ bạn xếp lên đầu. Dữ liệu đã lưu không đổi thì hình đứng yên. Cái gì `bbs` không biết thì ghi là không rõ.

- **Chặng của riêng bạn.** Khai báo vai, chặng và chỗ cần hỏi ý người trong `.babysit/factory/`, rồi chạy `bbs factory check`. Mấy tệp này đổi hình vẽ của xưởng, không đổi cách agent làm việc.
- **Nhịp giao việc.** `bbs factory flow` so 7 ngày gần nhất với 7 ngày trước đó: số thay đổi đã vào nhánh chính, thời gian từ commit đầu tiên tới lúc vào, và tỷ lệ việc sửa lỗi.
- **Bảo dưỡng.** Gõ `bbs factory upkeep on` thì mỗi tuần một agent sửa một chỗ đang làm tốn công tốn tiền. Mặc định là tắt. Agent làm một mình, chạy lệnh không hỏi xin quyền, sửa xong để chưa commit cho bạn xem.

[Tệp factory, flow và upkeep](docs/factory.md) (tiếng Anh)

## Mới chỉ có ý tưởng?

Mở một thư mục trống rồi gõ ý tưởng. Chưa có ý tưởng thì bỏ trống, agent hỏi về bạn rồi gợi ý ba cái.

```text
/bbs:autopilot "Trang đặt lịch cho phòng tập yoga của tôi"
```

Bạn trả lời nhiều nhất ba câu là có prototype để bấm thử. Từ đó, gõ `/bbs:autopilot` không kèm gì là agent làm bước kế tiếp:

1. **Cho người thật xem.** Agent làm một trang có sẵn prototype, hai bài đăng và một lệnh làm video ngắn. Trang chỉ lên mạng khi bạn đồng ý, còn bài thì bạn tự đăng.
2. **Nghe họ nói gì.** Bạn đưa số liệu và bình luận. Agent so với mốc đã đặt trước khi đăng rồi khuyên build, sửa hay dừng.
3. **Build thật.** Agent dựng sản phẩm từ [starter](docs/starters.md) đã kiểm thử, sau đó mỗi lần gõ là thêm một tính năng.
4. **Đưa lên mạng.** Gõ `/bbs:release`. Agent nói trước sẽ tạo những gì và tốn bao nhiêu.

Đang vội thì chọn build luôn sau khi xem prototype.

## Hôm nay bạn cần gì?

| Bạn muốn | Gõ |
|----------|-----|
| Thêm tính năng hoặc sửa lỗi | `/bbs:autopilot "<điều bạn muốn>"` |
| Bấm thử một màn hình trước khi build | `/bbs:design-ui "<màn hình>"` |
| Biết vì sao app chậm | `/bbs:perf-audit` |
| Sửa một chỗ đang làm tốn công tốn tiền trong code | `/bbs:autopilot upkeep` |
| Đưa lên mạng | `/bbs:release` |
| Làm video marketing ngắn | `/bbs:marketing-video "<mục tiêu>"` |
| Giao cả một dự án | `/bbs:team "<dự án>"` |

[Tất cả các lệnh](docs/skills.md) (tiếng Anh)

Một chuyện có thật: 2novel, sản phẩm của chính 2found, từng đứng hình khoảng bốn phút sau một lần hủy lớn. `/bbs:perf-audit` lần ra lỗi nằm ở đoạn code hoàn tiền, còn bản thân app chỉ dùng khoảng 1% một nhân CPU. Sửa xong còn khoảng 15 giây, không phải nâng server, và lần đo lại chỉ ra luôn nguyên nhân tiếp theo. [Đọc chi tiết](docs/performance-and-architecture.md#a-real-case) (tiếng Anh)

<a id="cấu-hình-foreman"></a>
<a id="foreman-dự-án-nhiều-ticket"></a>
<a id="team"></a>

## Giao cả một dự án

`/bbs:team` giống như thuê một đội làm sản phẩm. Bạn gặp đội hai lần:

1. **Lúc đầu**, bạn xác nhận đội sẽ làm gì và duyệt thiết kế, có prototype của cả sản phẩm.
2. **Lúc cuối**, bạn dùng thử sản phẩm rồi cho phát hành, hoặc nói chỗ cần sửa.

Ở giữa, đội tự thiết kế, build, review và kiểm thử theo từng giai đoạn, gần như không cần hỏi bạn. Team tốn hơn Autopilot và cần [Orca](https://www.onorca.dev). Cứ bắt đầu với Autopilot, khi nào muốn giao hẳn một dự án lớn thì chuyển sang Team. [Team làm việc ra sao](docs/team.md) (tiếng Anh)

## Nên biết trước

- **Bạn vẫn là người quyết.** Autopilot không tự commit tính năng, không push, không deploy. Commit duy nhất nó tạo là bộ khung của một project mới tinh.
- **Agent nào cũng theo luật git của bạn.** Ghi một lần trong `RELEASE.md` cách gộp code và khi nào phát hành. Ai clone repo về mà có cài 2factory, hay xưởng của [Soot](https://trysoot.com), đều làm giống nhau. `bbs delivery init` viết giúp bạn. [Các mục đặt được](.claude/skills/references/delivery-settings.md)
- **Bị kẹt thì agent nói.** Thiếu mật khẩu, trình duyệt hay test thì được báo là đang bị chặn, không tính là xong.
- **Dữ liệu sử dụng ở lại máy bạn.** 2factory chỉ ghi lịch sử chạy trên máy bạn, trong `~/.babysit/`. Code của bạn đi tới nhà cung cấp model mà agent vốn đang dùng.
- **Hỏi nhanh hay sửa một dòng** thì cứ hỏi thẳng agent, không cần tới 2factory.

## Công cụ khác của 2found

| Tiếp theo | Công cụ |
|-----------|---------|
| Đưa app lên máy chủ của bạn | [**2server**](https://github.com/2found/2server) |
| Giao việc hằng ngày cho một đội agent nhỏ | [**Soot**](https://trysoot.com) |
| Giúp khách tìm thấy sản phẩm | [**2market**](https://2found.dev/#2market), đang phát triển |

## Tài liệu (tiếng Anh)

[Cài đặt và xử lý lỗi](docs/install.md) · [Tất cả các lệnh](docs/skills.md) · [Theo dõi tiến độ](docs/companion-cli.md) · [Team](docs/team.md) · [Tốc độ và kiến trúc](docs/performance-and-architecture.md) · [Cài đặt nâng cao](docs/operations.md) · [Toàn bộ tài liệu trên 2found.dev](https://2found.dev/vi/docs/2build/)

Coding agent có thể đọc từ [llms.txt](llms.txt).

<details>
<summary>Dành cho lập trình viên: 2factory gồm những gì</summary>

2factory có hai phần: **skill** là các quy trình agent làm theo, còn **`bbs`** là công cụ dòng lệnh đi kèm, lưu kế hoạch, tiến độ và bằng chứng trên đĩa.

```bash
bbs dashboard                    # mở xưởng trên trình duyệt
bbs update                       # cập nhật công cụ và skill
bbs autopilot snapshot --json    # ticket hiện tại: trạng thái, chế độ, bằng chứng
bbs autopilot recover --json     # như trên, thêm trích đoạn để làm tiếp
bbs team next <parent-ticket>    # dự án cần làm gì tiếp
```

Chạy `bbs <lệnh> --help` để xem cách dùng, hoặc đọc [tài liệu bbs](docs/companion-cli.md) và [git flow](.claude/skills/references/git-flow.md).

- `.claude/skills/`: skill và tài liệu quy trình.
- `cmd/`, `internal/`: mã nguồn Go của `bbs`, gồm cả hook (`bbs hooks <name>`). Build bằng `go build -o bbs ./cmd/bbs`.
- `web/`: dashboard và giao diện xưởng ([contract](docs/factory-ui.md)), nhúng sẵn trong bản phát hành.
- `tests/`, `docs/`: bộ test và tài liệu.

Những đánh giá như việc to hay nhỏ, ảnh hưởng test nào đều là một bước rõ ràng, có ghi lại: xem [semantic-decision](.claude/skills/references/semantic-decision.md). Lịch sử chạy lưu dạng JSONL trong `~/.babysit/analytics/`.

</details>

2factory trước đây tên là 2build, trước nữa là babysit. Lệnh `bbs`, các skill `bbs:`, thư mục `.babysit`, repository `2found/2build` và plugin `2build` giữ nguyên tên để bản cài cũ vẫn chạy. Xem [quy chuẩn tên gọi](BRANDING.md) (tiếng Anh).

## Giấy phép

MIT. Xem [LICENSE](LICENSE).
