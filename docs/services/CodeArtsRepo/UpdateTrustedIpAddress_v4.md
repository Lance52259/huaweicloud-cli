# UpdateTrustedIpAddress

修改仓库ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "download_flag": 0,
    "ip_end": "string",
    "ip_start": "string",
    "ip_type": 0,
    "remark": "string",
    "upload_flag": 0,
    "view_flag": 0
  },
  "path": {
    "id": 1,
    "ip_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateTrustedIpAddress/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    白名单id。
  repository_id
    integer    **参数解释：**
    仓库id。
  ip_range
    string    **参数解释：**
    ip范围。
  ip_type
    integer    **参数解释：**
    格式类型。
    - 0，表示指定ip。
    - 1，表示ip范围。
    - 2，表示CIDR。
  ip_start
    string    **参数解释：**
    起始ip。
  ip_end
    string    **参数解释：**
    结束ip。
  view_flag
    integer    **参数解释：**
    是否允许访问代码仓库。
    - 0，表示禁止访问。
    - 1，表示允许访问。
  download_flag
    integer    **参数解释：**
    是否允许下载代码。
    - 0，表示禁止下载。
    - 1，表示允许下载。
  upload_flag
    integer    **参数解释：**
    是否允许提交代码。
    - 0，表示禁止提交。
    - 1，表示允许提交。
  remark
    string    **参数解释：**
    备注。
    **取值范围：**
    字符串长度不少于0，不超过200。
  created_at
    string    **参数解释：**
    创建时间。
    **参数解释：**
    MMM dd, yyyy hh:mm:ss a
  updated_at
    string    **参数解释：**
    更新时间。
    **参数解释：**
    MMM dd, yyyy hh:mm:ss a
  order_flag
    integer    **参数解释：**
    排序。
    - 0，表示默认规则。
    - 1，表示自定义规则。
```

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
