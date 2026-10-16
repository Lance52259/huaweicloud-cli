# UpdateClusterSetting

修改集群配置

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/clusters/{{cluster_id}}/setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言类型
  --cluster_id
    required    string    path    集群ID
  --hbase_modify_settings.[N].new_value
    required    string    body    设置的参数值
  --hbase_modify_settings.[N].parm_name
    required    string    body    待修改的参数名
  --is_reboot
    required    string    body    是否重启
  --hbase_modify_settings.[N].id
    optional    string    body    参数ID，可不传
```

## 请求示例

1. 执行 `hcloud CloudTable UpdateClusterSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudTable UpdateClusterSetting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hbase_modify_settings": [
      {
        "id": "value",
        "new_value": "value",
        "parm_name": "value"
      }
    ],
    "is_reboot": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CloudTable UpdateClusterSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  modify_result
    boolean    配置修改结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"modify_result\": true,\n}\n"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CloudTable.0140",
  "error_msg": "Invalid parameter project id or cluster id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
