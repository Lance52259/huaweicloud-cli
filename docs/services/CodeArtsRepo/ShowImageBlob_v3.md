# ShowImageBlob

获取一个仓库下特定分支的图片文件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}/branch/{{branch_name}}/image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --branch_name
    required    string    path    分支名称
  --repository_uuid
    required    string    path    仓库id
  --path
    required    string    query    图片路径
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowImageBlob/v3 --cli-profile=profileName --branch_name=value --repository_uuid=value --path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
