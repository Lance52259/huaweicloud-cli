# ListConfs

该接口用于查询配置文件列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listconfs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --limit
    optional    string    query    指定查询个数，默认值为10。
  --offset
    optional    string    query    指定查询起始值，默认值为1。
```

## 请求示例

```bash
hcloud CSS ListConfs/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  confs.[N].name
    string    配置文件名称。
  confs.[N].status
    string    配置文件状态。
  confs.[N].confContent
    string    配置文件内容。
  confs.[N].setting.workers
    integer    并行执行管道的Filters+Outputs阶段的工作线程数，默认值为CPU核数。
  confs.[N].setting.batch_size
    integer    单个工作线程在尝试执行其Filters和Outputs之前将从inputs收集的最大事件数，该值较大通常更有效，但会增加内存开销，默认为125。
  confs.[N].setting.batch_delay_ms
    integer    每个event被pipeline调度等待的最小时间。 单位毫秒。
  confs.[N].setting.queue_type
    string    用于事件缓冲的内部队列模型。memory 为基于内存的传统队列，persisted为基于磁盘的ACKed持久化队列，默认值为memory。
  confs.[N].setting.queue_check_point_writes
    integer    如果使用持久化队列，则表示强制执行检查点之前写入的最大事件数，默认值为1024。
  confs.[N].setting.queue_max_bytes_mb
    integer    如果使用持久化队列，则表示持久化队列的总容量（以兆字节MB为单位），确保磁盘的容量大于该值，默认值为1024。
  confs.[N].updateAt
    string    更新时间。
  confs.[N].desc
    string    **参数解释**：
    配置文件描述。
    **取值范围**：
    长度不超过128个字符。
  confs.[N].sensitiveWordsShielding
    boolean    是否隐藏敏感词
  totalSize
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "confs": [
    {
      "confContent": "xxxxxxxx",
      "name": "conf1",
      "setting": {
        "batchDelayMs": 50,
        "batchSize": 125,
        "queueCheckPointWrites": 1024,
        "queueMaxBytesMb": 1024,
        "queueType": "persisted",
        "workers": 2
      },
      "status": "available",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
