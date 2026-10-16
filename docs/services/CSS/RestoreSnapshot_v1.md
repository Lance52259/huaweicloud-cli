# RestoreSnapshot

该接口用于手动恢复一个快照。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/{{snapshot_id}}/restore`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    恢复快照所属的集群ID。
  --snapshot_id
    required    string    path    快照ID。
  --target_cluster
    required    string    body    快照要恢复到的集群的ID。
  --indices
    optional    string    body    指定要恢复的索引名称，多个索引用逗号隔开，默认恢复所有索引。支持使用“\*”匹配多个索引，例如：2018-06\*，表示恢复名称前缀是2018-06的所有索引的数据。
    
    0～1024个字符，不能包含空格和大写字母，且不能包含\"\\<|>/?特殊字符。
  --rename_pattern
    optional    string    body    匹配要恢复的索引规则，最大支持1024个字符。根据此处定义的过滤条件去恢复符合条件的索引，过滤条件请使用正则表达式。
    
    0～1024个字符，不能包含空格和大写字母，且不能包含\"\\<|>/?,特殊字符。
    
     renamePattern参数与renameReplacement参数必须同时设置才能生效。
  --rename_replacement
    optional    string    body    索引重命名的规则。0～1024个字符，不能包含空格和大写字母，且不能包含\"\\<|>/?,特殊字符。例如，“restored_index_$1”表示在所有恢复的索引名称前面加上“restored_”。
    
    
     renamePattern参数与renameReplacement参数必须同时设置才能生效。
  --replace_exist_indices
    optional    boolean    body    替换已存在的索引。
```

## 请求示例

1. 执行 `hcloud CSS RestoreSnapshot/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS RestoreSnapshot/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "indices": "value",
    "rename_pattern": "value",
    "rename_replacement": "value",
    "replace_exist_indices": true,
    "target_cluster": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

```bash
hcloud CSS RestoreSnapshot/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
