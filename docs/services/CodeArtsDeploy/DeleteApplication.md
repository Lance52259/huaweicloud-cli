# DeleteApplication

根据应用id删除应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`DELETE /v1/applications/{{app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud CodeArtsDeploy DeleteApplication --cli-profile=profileName --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.id
    string    创建的应用id
  result.name
    string    创建应用名称
  result.region
    string    应用所属区域
  result.arrange_infos.[N].id
    string    创建的部署任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "arrange_infos": [
      {
        "id": "5d55203938db46939cd41a66ef2c4a52"
      }
    ],
    "id": "20168cbc8504479d84f118ae72f87763",
    "name": "test_app",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
