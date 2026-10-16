# CreateAutoCreatePolicy

该接口用于设置自动创建快照，默认一天创建一个快照。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/index_snapshot/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定要自动创建快照的集群ID。
  --enable
    required    string    body    是否开启自动创建快照策略。
    - true：表示开启自动创建快照策略。
    - false：表示关闭自动创建快照策略。
  --delete_auto
    optional    string    body    表示关闭自动创建快照策略时，是否需要清除所有自动创建的快照。 默认为“false”，表示不会删除之前已自动创建的快照。 设置为true，表示在关闭自动创建快照策略的同时，删除所有已创建的快照。
  --frequency
    optional    string    body    自动创建快照的执行频次。
  --indices
    optional    string    body    需要备份的索引名。*代表所有索引。
  --keepday
    optional    integer    body    自定义设置快照保留的天数，范围是1～90。系统在半点时刻会自动删除超过保留天数的快照。
    
    > 当enable为true时该字段为必选字段
  --period
    optional    string    body    每天创建快照的时刻，只支持整点，后面需加上时区，格式为“HH:mm z”，“HH:mm”表示整点时间，“z”表示时区。
    比如“00:00 GMT+08:00”、“01:00 GMT+08:00”等。
    
    > 当enable为true时该字段为必选字段
  --prefix
    optional    string    body    自动创建快照的名称前缀，需要用户自己手动输入。
    只能包含1~32位小写字母、数字、中划线或者下划线，并且以小写字母开头。
    
    > 当enable为true时该字段为必选字段
```

## 请求示例

1. 执行 `hcloud CSS CreateAutoCreatePolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS CreateAutoCreatePolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delete_auto": "value",
    "enable": "value",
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
hcloud CSS CreateAutoCreatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
