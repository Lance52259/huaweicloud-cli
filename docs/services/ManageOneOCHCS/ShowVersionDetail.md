# ShowVersionDetail

根据用户id查询操作id与版本号

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v1/operations/{{userIdentity}}/versions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --userIdentity
    required    string    path    操作用户Id。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowVersionDetail --cli-profile=profileName --userIdentity=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  details
    array    id与版本号列表。
  details.id
    string    id
  details.version
    integer    版本号。
  total
    integer    返回数据总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "details": [
    {
      "id": "string",
      "version": 0
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
