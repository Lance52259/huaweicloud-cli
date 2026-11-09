# CountGcnResourceByTag

通过标签查询中心网络资源数量。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcn/resource-instances/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --matches.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --matches.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --sys_tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CountGcnResourceByTag/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CountGcnResourceByTag/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CountGcnResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前列表中资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
