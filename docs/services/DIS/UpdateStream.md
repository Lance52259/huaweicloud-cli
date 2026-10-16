# UpdateStream

本接口用于更新指定通道的通道信息。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/streams/{{stream_name}}`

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
    required    string    body    待更新的通道名称。
  --auto_scale_enabled
    optional    boolean    body    是否开启自动扩缩容。
    
    - true：开启自动扩缩容。
    - false：关闭自动扩缩容。
    
    默认不开启。
  --auto_scale_max_partition_count
    optional    integer    body    当自动扩缩容启用时，自动扩容的最大分片数。
  --auto_scale_min_partition_count
    optional    integer    body    当自动扩缩容启用时，自动缩容的最小分片数。
  --data_duration
    optional    integer    body    数据保留时长。
    
    取值范围：24~72。
    
    单位：小时。
    
    空表示使用缺省值。
  --data_schema
    optional    string    body    用于描述用户JSON、CSV格式的源数据结构，采用Avro Schema的语法描述。
  --data_type
    optional    string    body    源数据类型。
    
    - BLOB：存储在数据库管理系统中的一组二进制数据。
    - JSON：一种开放的文件格式，以易读的文字为基础，用来传输由属性值或者序列性的值组成的数据对象。
    - CSV：纯文本形式存储的表格数据，分隔符默认采用逗号。
    
    缺省值：BLOB。
```

## 请求示例

1. 执行 `hcloud DIS UpdateStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS UpdateStream --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_scale_enabled": true,
    "auto_scale_max_partition_count": 1,
    "auto_scale_min_partition_count": 1,
    "data_duration": 1,
    "data_schema": "value",
    "data_type": "value",
    "stream_name": "value"
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS UpdateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
