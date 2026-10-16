# ShowIntelligentDiagnosisInstanceInfosPerMetric

获取某个指标的异常实例信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/diagnosis-instance-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --limit
    required    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --metric_name
    required    string    query    指标名。
  --offset
    required    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "metric_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前指标的异常实例总数。
  instance_infos.[N].instance_id
    string    实例ID。
  instance_infos.[N].master_node_id
    string    主节点ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_infos": [
    {
      "instance_id": "6206d5be05914703938ff9dfe5c07d34in07",
      "master_node_id": "7fe925aa8bab4cc9bac3990a94386c29no07"
    },
    {
      "instance_id": "cbdb32e08f0440158c4f2998dbf69b14in07",
      "master_node_id": "3e90e7b99b964dca9704b3af903fcb41no07"
    },
    {
      "instance_id": "325af119c2ca4e77b1deb4810a9b921bin07",
      "master_node_id": "f4dfb362039a45818e59416abc9a5ca6no07"
    },
    {
      "instance_id": "9e8b52a5b6e84f4a9e4db01235b1c770in07",
      "master_node_id": "408666cd6f104133ad0685b722f88cffno07"
    },
    {
      "instance_id": "5814254f12f74d16bd0a93885b00867fin07",
      "master_node_id": "637d96ffbf6745ff835445fe87d08fc5no07"
    },
    {
      "instance_id": "d0da4882ebdf44bd9d3f1edf9b0bd4a2in07",
      "master_node_id": "7a670f4ecdf14db5a4b5df737b0911a5no07"
    }
  ],
  "total_count": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
