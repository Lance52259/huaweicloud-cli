# CommitSyntaxConversion

提交语法转换。只有migration_project_status为"READY"时才能调用该接口。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/migration-projects/{{migration_project_id}}/syntax-conversion`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_project_id
    required    string    path    迁移项目ID。
```

## 请求示例

```bash
hcloud UGO CommitSyntaxConversion --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
