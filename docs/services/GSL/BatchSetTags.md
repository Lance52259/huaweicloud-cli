# BatchSetTags

批量设置/取消设置标签接口

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-tags/batch-set`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --file_temp_id
    optional    integer    body    临时文件ID
  --iccids.[N]
    optional    array<string>    body    iccid列表，最多支持传入500个iccid。sim_card_ids与iccids不能同时为空，sim_card_ids参数为空则根据iccids参数处理
  --sim_card_ids.[N]
    optional    array<integer>    body    SIM卡id列表，最多500.sim_card_ids与iccids不能同时为空，sim_card_ids参数为空则根据iccids参数处理
  --tag_ids.[N]
    optional    array<integer>    body    绑定的标签id列表，最多10
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GSL BatchSetTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL BatchSetTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "file_temp_id": 158123456,
    "iccids": [
      {}
    ],
    "sim_card_ids": [
      {}
    ],
    "tag_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GSL BatchSetTags --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "GSL.00010001",
  "error_msg": "请求携带的token无效。"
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
