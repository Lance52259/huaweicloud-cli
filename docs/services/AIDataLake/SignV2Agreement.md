# SignV2Agreement

签署租户协议，用户通过该接口签署租户协议。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/agreement`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agreements.[N].agreement_name
    required    string    body    **参数解释**：协议名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的英文字母、数字、下划线和中划线的组合。
    **默认取值**：不涉及。
  --agreements.[N].version
    required    string    body    **参数解释**：协议版本号。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的英文字母、数字、下划线、中划线和小数点的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake SignV2Agreement --cli-profile=profileName --agreements.[N].agreement_name=value --agreements.[N].version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
