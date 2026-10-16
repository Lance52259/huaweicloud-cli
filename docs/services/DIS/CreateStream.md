# CreateStream

本接口用于创建通道。

- 创建通道时，需指定通道类型（普通、高级）、分区数量。
- 一个账号默认最多可以创建10个高级通道分区和50个普通通道分区，可提交工单增加配额。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/streams`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --partition_count
    required    integer    body    分区数量。
    
    分区是DIS数据通道的基本吞吐量单位。
  --stream_name
    required    string    body    通道名称。
    
    通道名称由字母、数字、下划线和中划线组成，长度为1～64字符。
  --auto_scale_enabled
    optional    boolean    body    是否开启自动扩缩容。
    
    - true：开启自动扩缩容。
    - false：关闭自动扩缩容。
    
    默认不开启。
  --auto_scale_max_partition_count
    optional    integer    body    当自动扩缩容启用时，自动扩容的最大分片数。
  --auto_scale_min_partition_count
    optional    integer    body    当自动扩缩容启用时，自动缩容的最小分片数。
  --compression_format
    optional    string    body    数据的压缩类型，目前支持：
    
    - snappy
    
    - gzip
    
    - zip
    
    默认不压缩。
  --csv_properties.delimiter
    optional    string    body    数据分隔符。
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
  --stream_type
    optional    string    body    通道类型。
    
    - COMMON：普通通道，表示1MB带宽。
    - ADVANCED：高级通道，表示5MB带宽。
  --sys_tags.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 值必须为_sys_enterprise_project_id。
  --sys_tags.[N].value
    optional    string    body    值。
    
    - 对应的是企业项目ID，需要在企业管理页面获取。
    
    - 36位UUID。
  --tags.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].value
    optional    string    body    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
```

## 请求示例

1. 执行 `hcloud DIS CreateStream --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS CreateStream --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_scale_enabled": true,
    "auto_scale_max_partition_count": 1,
    "auto_scale_min_partition_count": 1,
    "compression_format": "value",
    "csv_properties": {
      "delimiter": "value"
    },
    "data_duration": 1,
    "data_schema": "value",
    "data_type": "value",
    "partition_count": 1,
    "stream_name": "value",
    "stream_type": "value",
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DIS CreateStream --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
