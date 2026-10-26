# UpdateDrugDatabase

更新药物数据库

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/drug/databases/{{database_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_id
    required    string    path    数据库id
  --shareable
    required    boolean    body    是否共享
```

## 请求示例

```bash
hcloud eiHealth UpdateDrugDatabase/v1 --cli-profile=profileName --project_id=value --database_id=value --shareable=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
