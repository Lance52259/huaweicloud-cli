# DeleteWebHook

删除项目的一个webhook。

幂等方法，可以多次调用，无论hook是否可用。

- 云服务：OpenSource（OpenSource）
- 接口版本：v1
- 请求方式：`DELETE /v1/projects/{{namespace}}/{{project}}/hooks/{{hook_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
