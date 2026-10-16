# UpdateVendorAccount

修改所有云厂商（阿里云、AWS、Azure和HCS等）账号信息。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/vendor-account/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    **参数解释：**
    唯一标识id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --account_name
    optional    string    body    **参数解释：**
    账户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --ak
    optional    string    body    **参数解释：**
    访问密钥id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --sk
    optional    string    body    **参数解释：**
    访问密钥密码。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud COC UpdateVendorAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateVendorAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_name": "value",
    "ak": "value",
    "sk": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "688b32521c083f512c338cf2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
