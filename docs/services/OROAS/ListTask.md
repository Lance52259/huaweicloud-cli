# ListTask

查询任务列表

- 云服务：OROAS（OROAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/oroas/{{service_group}}/{{service_type}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Apig-AppCode
    required    string    header    用户凭证
  --service_group
    required    string    path    服务类别，针对不同服务类场景，为用户提前填充对应值，用户侧不需单独赋值；当前仅支持 二维切割 2dcut ，便于后续扩展
  --service_type
    required    string    path    子服务类型，针对不同服务，为用户提前填充对应值，用户侧不需单独赋值；服装切割固定为 irregular-textile，雕刻机切割固定为 engraving-machine-cutting， 板材切割固定为 regular-plate
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为300，取值范围[1,300]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
```

## 请求示例

1. 执行 `hcloud OROAS ListTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OROAS ListTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_group": "value",
    "service_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud OROAS ListTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  tasks.[N].id
    string    任务编号
  tasks.[N].status
    string    状态
  tasks.[N].start_time
    string    开始时间（UTC）
  tasks.[N].end_time
    string    结束时间（UTC）
  tasks.[N].create_time
    string    创建时间（UTC）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "tasks": [
    {
      "create_time": "2021-08-10T05:58:05Z",
      "end_time": "2021-08-10T05:58:05Z",
      "id": "86cbefe9-2adc-4186-b11b-dd4e4aabc36d",
      "start_time": "2021-08-10T05:58:05Z",
      "status": "Running"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
