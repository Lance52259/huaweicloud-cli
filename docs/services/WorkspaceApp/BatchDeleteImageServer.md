# BatchDeleteImageServer

批量删除镜像实例。
* 忽略不存在的镜像实例，响应正常。
* 不允许操作状态为 `创建中`、`镜像创建中`的实例，响应异常。
* 不支持资源关联发生变化后，请求删除镜像实例关联资源，任务响应异常。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/image-servers/actions/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --items.[N]
    required    array<string>    body    唯一标识。
  --recursive
    optional    boolean    body    是否同时删除镜像实例关联资源：
    **⚠ 警告: 关联资源删除，对应的应用将不可用**
    * `true` 同时删除关联资源，包括APS服务器组，APS服务器，应用组相关资源。镜像产物相关信息保留。
    * `false` 只删除镜像实例记录，保留关联资源。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp BatchDeleteImageServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp BatchDeleteImageServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "items": [
      {}
    ],
    "recursive": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchDeleteImageServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
