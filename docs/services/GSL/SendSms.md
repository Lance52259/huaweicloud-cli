# SendSms

发送短信，接口仅支持开通短信套餐的中国移动与中国电信卡调用。

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sms-send-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GSL SendSms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL SendSms --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cids": [
      {}
    ],
    "file_temp_id": 1,
    "order_id": 1,
    "sms_content": "value",
    "template_id": 1
  }
}
```

```bash
hcloud GSL SendSms --cli-profile=profileName --cli-jsonInput=request.json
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
