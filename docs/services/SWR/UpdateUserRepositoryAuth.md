# UpdateUserRepositoryAuth

更新镜像权限

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PATCH /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/access`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --[N].auth
    optional    integer    body    用户权限，7表示管理权限，3表示编辑权限，1表示读取权限
  --[N].user_id
    optional    string    body    用户id，需要从IAM服务获取
  --[N].user_name
    optional    string    body    用户名，需要从IAM服务获取
```

## 请求示例

1. 执行 `hcloud SWR UpdateUserRepositoryAuth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateUserRepositoryAuth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auth": 1,
    "user_id": "value",
    "user_name": "value"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

```bash
hcloud SWR UpdateUserRepositoryAuth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
