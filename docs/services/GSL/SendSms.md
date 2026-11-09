# SendSms

发送短信，接口仅支持开通短信套餐的中国移动与中国电信卡调用。

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sms-send-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --sms_content
    required    string    body    短信内容
  --cids.[N]
    optional    array<string>    body    容器ID
  --file_temp_id
    optional    integer    body    临时文件ID
  --order_id
    optional    integer    body    批次号
  --template_id
    optional    integer    body    模板id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GSL SendSms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL SendSms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cids": [
      {}
    ],
    "file_temp_id": 158123456,
    "order_id": 3639843601089536,
    "sms_content": "test",
    "template_id": 4316454412354560
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GSL SendSms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
