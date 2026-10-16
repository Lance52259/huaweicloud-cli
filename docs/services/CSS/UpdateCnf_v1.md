# UpdateCnf

该接口用于更新配置文件。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定更新配置文件的集群ID。
  --conf_content
    required    string    body    配置文件内容。
  --name
    required    string    body    配置文件名称。4～32个字符，只能包含数字、字母、中划线和下划线，且必须以字母开头。
  --setting.queue_type
    required    string    body    用于事件缓冲的内部队列模型。memory 为基于内存的传统队列，persisted为基于磁盘的ACKed持久化队列，默认值为memory。
  --desc
    optional    string    body    **参数解释**：
    配置文件描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不超过128个字符。
    **默认取值**：
    不涉及
  --sensitive_words.[N]
    optional    array<string>    body    敏感字符替换
    输入需要隐藏的敏感字串列表。配置隐藏字符串列表后，在返回的配置内容中，会将所有在列表中的字串隐藏为***（列表最大支持20条，单个字串最大长度512字节）
  --setting.batch_delay_ms
    optional    integer    body    每个event被pipeline调度等待的最小时间。 单位毫秒。
  --setting.batch_size
    optional    integer    body    单个工作线程在尝试执行其Filters和Outputs之前将从inputs收集的最大事件数，该值较大通常更有效，但会增加内存开销，默认为125。
  --setting.queue_check_point_writes
    optional    integer    body    如果使用持久化队列，则表示强制执行检查点之前写入的最大事件数，默认值为1024。
  --setting.queue_max_bytes_mb
    optional    integer    body    如果使用持久化队列，则表示持久化队列的总容量（以兆字节MB为单位），确保磁盘的容量大于该值，默认值为1024。
  --setting.workers
    optional    integer    body    并行执行管道的Filters+Outputs阶段的工作线程数，默认值为CPU核数。
```

## 请求示例

1. 执行 `hcloud CSS UpdateCnf/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateCnf/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conf_content": "value",
    "desc": "value",
    "name": "value",
    "sensitive_words": [
      {}
    ],
    "setting": {
      "batch_delay_ms": 1,
      "batch_size": 1,
      "queue_check_point_writes": 1,
      "queue_max_bytes_mb": 1,
      "queue_type": "value",
      "workers": 1
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateCnf/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
