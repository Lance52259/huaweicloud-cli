# BatchSetAttributes

批量设置自定义属性接口

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-cards/attributes/batch-set`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --attributes.[N].customer_attribute1
    optional    string    body    自定义属性一
  --attributes.[N].customer_attribute2
    optional    string    body    自定义属性二
  --attributes.[N].customer_attribute3
    optional    string    body    自定义属性三
  --attributes.[N].customer_attribute4
    optional    string    body    自定义属性四
  --attributes.[N].customer_attribute5
    optional    string    body    自定义属性五
  --attributes.[N].customer_attribute6
    optional    string    body    自定义属性六
  --attributes.[N].iccid
    optional    string    body    iccid，如果SIM卡标识传0则表示需要根据iccid处理。
  --attributes.[N].sim_card_id
    optional    integer    body    SIM卡标识，如果SIM卡标识传0则表示需要根据iccid处理。
  --file_temp_id
    optional    integer    body    临时文件ID，如果通过接口调用，此字段为空
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GSL BatchSetAttributes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL BatchSetAttributes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attributes": [
      {
        "customer_attribute1": "attr1",
        "customer_attribute2": "attr2",
        "customer_attribute3": "attr3",
        "customer_attribute4": "attr4",
        "customer_attribute5": "attr5",
        "customer_attribute6": "attr6",
        "iccid": "89860622330010641805",
        "sim_card_id": 158123456
      }
    ],
    "file_temp_id": 158123456
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GSL BatchSetAttributes --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "sim_card_id:不能为null"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
