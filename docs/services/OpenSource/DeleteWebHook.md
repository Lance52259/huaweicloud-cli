# DeleteWebHook

删除项目的一个webhook。

幂等方法，可以多次调用，无论hook是否可用。

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`DELETE /v1/projects/{{namespace}}/{{project}}/hooks/{{hook_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --hook_id
    required    integer    path    Hook ID
  --namespace
    required    string    path    仓库所属空间
  --project
    required    string    path    仓库名
```

## 请求示例

```bash
hcloud OpenSource DeleteWebHook --cli-profile=profileName --hook_id=1 --namespace=value --project=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
