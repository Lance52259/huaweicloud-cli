# DeleteTags

删除资源标签。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{resource_type}}/{{resource_id}}/tags/delete`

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
```

## 请求示例

```bash
hcloud GA DeleteTags --cli-profile=profileName --resource_id=value --resource_type=value --tags.[N].key=value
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
