# StartAutoCreateSnapshots

该接口用于打开自动备份功能

- 云服务：CSS（CSS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/snapshots/policy/open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    快照所属的集群的ID。
  --keepday
    required    integer    body    设置快照保留的天数，范围是1～90。系统在半点时刻会自动删除超过保留天数的快照。
  --prefix
    required    string    body    自动创建的快照名称前缀，需要用户自己手动输入。只能包含1~32位小写字母、数字、中划线或者下划线，并且以小写字母开头。
  --frequency
    optional    string    body    自动创建快照的执行频次。
  --indices
    optional    string    body    指定要恢复的索引名称，多个索引用逗号隔开，默认恢复所有索引。支持使用“\*”匹配多个索引，例如：2018-06\*，表示恢复名称前缀是2018-06的所有索引的数据。
    0～1024个字符，不能包含空格和大写字母，且不能包含\"\\<|>/?特殊字符。
    默认值为\*，表示恢复所有索引。
  --period
    optional    string    body    每天创建快照的时刻，只支持整点，后面需加上时区，格式为“HH:mm z”，“HH:mm”表示整点时间，“z”表示时区。比如“00:00 GMT+08:00”、“01:00 GMT+08:00”等。
```

## 请求示例

1. 执行 `hcloud CSS StartAutoCreateSnapshots/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS StartAutoCreateSnapshots/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "frequency": "value",
    "indices": "value",
    "keepday": 1,
    "period": "value",
    "prefix": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS StartAutoCreateSnapshots/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
