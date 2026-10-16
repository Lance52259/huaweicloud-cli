# AddWafWhiteIpRule

防护策略web-cc黑白名单-创建黑白名单规则

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`POST /v2/aad/policies/waf/blackwhite-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    body    域名+端口组合，标准端口80/443无须加端口。
  --ips.[N]
    required    array<string>    body    待添加ip/ip段
  --overseas_type
    required    integer    body    防护区域,0-大陆,1-海外
  --type
    required    integer    body    0-黑名单，1-白名单
```

## 请求示例

1. 执行 `hcloud AAD AddWafWhiteIpRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD AddWafWhiteIpRule/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_name": "value",
    "ips": [
      {}
    ],
    "overseas_type": 1,
    "type": 1
  }
}
```

```bash
hcloud AAD AddWafWhiteIpRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
