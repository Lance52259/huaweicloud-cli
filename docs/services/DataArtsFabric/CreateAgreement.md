# CreateAgreement

注册租户协议

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/agreement`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agreements.[N].agreement_name
    optional    string    body    协议名称。只能包含字母、数字、下划线和中划线，且长度为1到64个字符
  --agreements.[N].agreement_version
    optional    string    body    协议版本号。只能包含字母和数字，且长度为1到32个字符
```

## 请求示例

```bash
hcloud DataArtsFabric CreateAgreement --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
