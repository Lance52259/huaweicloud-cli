# ShowOrderCatalogue

获取服务单目录列表

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`GET /v1/orders/catalogue`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud DCOS ShowOrderCatalogue --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].code
    string    服务单类型编码
  [N].type
    string    类型
  [N].sub_type
    string    子类型
  [N].subscribe
    boolean    是否已开通
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "code": "it001",
    "sub_type": "设备拔插电源线",
    "subscribe": true,
    "type": "设备运维"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "{*}": {
    "error_code": "string",
    "error_msg": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
