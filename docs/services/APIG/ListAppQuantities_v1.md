# ListAppQuantities

查询租户名下的APP概况：已进行API访问授权的APP个数，未进行API访问授权的APP个数。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`GET /v1.0/apigw/resources/outline/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud APIG ListAppQuantities/v1 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  authed_nums
    integer    已进行API访问授权的APP个数
  unauthed_nums
    integer    未进行API访问授权的APP个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authed_nums": 2,
  "unauthed_nums": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
