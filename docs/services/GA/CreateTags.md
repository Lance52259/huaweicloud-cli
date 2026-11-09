# CreateTags

创建资源标签。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/{{resource_type}}/{{resource_id}}/tags/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    path    资源ID。
  --resource_type
    required    string    path    资源类型，取值范围：
    - ga-accelerators：加速实例
    - ga-listeners：监听器
  --tags.[N].key
    required    string    body    标签键，取值范围：
    - key不能为空，长度1~128个字符（中文也可以输入128个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : = + - @。
    - _sys_开头属于系统标签，租户不能输入。
  --tags.[N].value
    required    string    body    标签值，取值范围：
    - 长度0~255个字符（中文也可以输入255个字符）。
    - 可用 UTF-8 格式表示的字母（包含中文）、数字和空格，以及以下字符_ . : / = + - @。
    - 资源标签值可以为空（empty or null）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 204）字段：

```text
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
