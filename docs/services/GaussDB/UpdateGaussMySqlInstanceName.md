# UpdateGaussMySqlInstanceName

修改实例名称。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/name`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --name
    required    string    body    实例名称。
    
    用于表示实例的名称，同一租户下，同类型的实例名可重名。取值范围：最小为4个字符，最大为64个字符且不超过64个字节（注意：一个中文字符占用3个字节），必须以字母或中文开头，区分大小写，可以包含字母、数字、中划线、下划线或中文，不能包含其他特殊字符。
  --is_modify_node_name
    optional    string    body    是否同步修改节点名称，取值：true或false, 默认值为true。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateGaussMySqlInstanceName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateGaussMySqlInstanceName --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_modify_node_name": "value",
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateGaussMySqlInstanceName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    修改实例名称的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0f6b6a9e-bd39-4e95-9374-e4d134e5a3d1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
