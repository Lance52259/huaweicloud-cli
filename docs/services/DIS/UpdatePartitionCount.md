# UpdatePartitionCount

本接口用于变更指定通道中的分区数量。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/streams/{{stream_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stream_name
    required    string    path    需要变更分区数量的通道名称。
  --stream_name
    required    string    body    需要变更分区数量的通道名称。
  --target_partition_count
    required    integer    body    变更的目标分区数量。
    
    取值为大于0的整数。
    
    设置的值大于当前分区数量表示扩容，小于当前分区数量表示缩容。
    
    注意：
    
    每个通道在一小时内扩容和缩容总次数最多5次，且一小时内扩容或缩容操作有一次成功则最近一小时内不允许再次进行扩容或缩容操作。
```

## 请求示例

```bash
hcloud DIS UpdatePartitionCount --cli-profile=profileName --project_id=value --stream_name=value --stream_name=value --target_partition_count=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
