# UpdateTrustedIpAddress

修改仓库ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    integer    path    **参数解释：**
    仓库id，代码仓首页，Repository ID后的数字Id。
  --ip_id
    required    integer    path    **参数解释：**
    ip白名单id。
  --download_flag
    optional    integer    body    **参数解释：**
    是否允许下载代码。
    - 0，表示禁止下载。
    - 1，表示允许下载。
  --ip_end
    optional    string    body    **参数解释：**
    结束ip。
  --ip_start
    optional    string    body    **参数解释：**
    起始ip。
  --ip_type
    optional    integer    body    **参数解释：**
    格式类型。
    - 0，表示指定ip。
    - 1，表示ip范围。
    - 2，表示CIDR。
  --remark
    optional    string    body    **参数解释：**
    备注。
    **取值范围：**
    字符串长度不少于0，不超过200。
  --upload_flag
    optional    integer    body    **参数解释：**
    是否允许提交代码。
    - 0，表示禁止提交。
    - 1，表示允许提交。
  --view_flag
    optional    integer    body    **参数解释：**
    是否允许访问代码仓库。
    - 0，表示禁止访问。
    - 1，表示允许访问。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "download_flag": 1,
    "ip_end": "value",
    "ip_start": "value",
    "ip_type": 1,
    "remark": "value",
    "upload_flag": 1,
    "view_flag": 1
  },
  "path": {
    "id": 1,
    "ip_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_flag": 1,
  "id": 19326,
  "ip_end": "1:1:1:1:1:1:1:1",
  "ip_range": "1:1:1:1:1:1:1:1",
  "ip_start": "1:1:1:1:1:1:1:1",
  "ip_type": 0,
  "order_flag": 1,
  "remark": "",
  "repository_id": 2111897848,
  "upload_flag": 1,
  "view_flag": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
