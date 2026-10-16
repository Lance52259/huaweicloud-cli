# PushPortalInfo

支持用户通过此接口根据主页ID催审。主页需要在与其关联的服务号审核通过之后才能催审。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/portals/{{portal_id}}/push`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --portal_id
    required    string    path    主页ID。
```

## 请求示例

```bash
hcloud KooMessage PushPortalInfo --cli-profile=profileName --portal_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.log_id
    string    主页申请记录ID。
  data.data.message
    string    返回信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "log_id": "18858",
      "message": "催审成功"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
