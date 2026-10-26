# ListApiQuantities

查询租户名下的API概况：已发布到RELEASE环境的API个数，未发布到RELEASE环境的API个数。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/resources/outline/apis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud APIG ListApiQuantities/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_num
    integer    API总个数
  nums_on_release
    integer    已发布到release环境的API个数
  nums_off_release
    integer    未发布到release环境的API个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nums_off_release": 2,
  "nums_on_release": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
