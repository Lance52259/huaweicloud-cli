# ShowPolicy

查询策略详情

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/cnad/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
```

## 请求示例

```bash
hcloud AAD ShowPolicy/v1 --cli-profile=profileName --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略id
  package_id
    string    实例id
  name
    string    策略名
  clean_threshold
    integer    清洗阈值
  pop_policy.block_location.[N]
    array<string>    位置封禁列表
  pop_policy.block_protocol.[N]
    array<string>    协议封禁列表
  pop_policy.bw_list.black_ip_list.[N]
    array<string>    黑名单列表
  pop_policy.bw_list.white_ip_list.[N]
    array<string>    白名单列表
  pop_policy.connection_protection
    boolean    是否开启连接防护
  pop_policy.connection_protection_list.[N]
    array<string>    连接防护列表
  pop_policy.fingerprint_count
    integer    指纹数
  pop_policy.port_block_count
    integer    端口封禁数
  pop_policy.watermark_count
    integer    水印数
  pop_policy.if_exist_traffic
    boolean    是否存在流量
  pop_policy.pop
    string    固定值ALL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clean_threshold": 120,
  "id": "798d8975-f7cf-490f-b990-747ebaf41248",
  "name": "sadf",
  "package_id": "09b5ae8e-ae05-49ff-80fc-8bdf68c16499",
  "pop_policy": {
    "block_location": [],
    "block_protocol": [],
    "bw_list": {
      "black_ip_list": [],
      "white_ip_list": []
    },
    "connection_protection": false,
    "connection_protection_list": [],
    "fingerprint_count": 0,
    "if_exist_traffic": false,
    "pop": "ALL",
    "port_block_count": 0,
    "watermark_count": 0
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
