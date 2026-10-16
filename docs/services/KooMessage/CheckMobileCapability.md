# CheckMobileCapability

用户在下发智能信息前，通过此接口批量查询对应手机的智能信息解析能力。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim/mobile-capabilities/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --mobiles.[N]
    required    array<string>    body    待查询的手机号码，一次最多请求100个。
    
    >不加密时，参数可传入纯手机号或国家码加手机号，国家码不带“+”号，例如国内手机号“131****0000”，参数可传入“131****0000”、“86131****0000”、“0086131****0000”。使用SHA1加密，mobiles传入号码国家码与手机号码的SHA1算法后的摘要，国家码格式为纯数字，不带“+”，去掉前面的0，例如国内手机号“131****0000”，使用“86131****0000”进行SHA1加密。
  --encryption_alg
    optional    string    body    加密类型。
    
    - NONE：不加密
    - SHA1：使用SHA1加密算法加密
    
    > 默认为NONE。
  --tpl_id
    optional    string    body    智能信息模板ID，由9位数字组成。
    > - 填写时，根据该模板所支持的厂商返回手机终端展示智能信息的能力状态
    > - 不填则返回手机终端在所有厂商展示智能信息的能力状态
```

## 请求示例

1. 执行 `hcloud KooMessage CheckMobileCapability --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CheckMobileCapability --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "encryption_alg": "value",
    "mobiles": [
      {}
    ],
    "tpl_id": "value"
  }
}
```

```bash
hcloud KooMessage CheckMobileCapability --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  supported_mobiles.[N]
    array<string>    支持智能信息手机号码列表。
  unsupported_mobiles.[N]
    array<string>    不支持智能信息手机号码列表。
  tpl_id
    string    智能信息模板ID，由9位数字组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "supported_mobiles": [
    "131****0000"
  ],
  "tpl_id": "600000001",
  "unsupported_mobiles": [
    "131****0001"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
