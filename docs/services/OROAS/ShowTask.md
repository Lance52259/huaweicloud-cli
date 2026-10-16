# ShowTask

获取任务详情

- 云服务：OROAS（OROAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/oroas/{{service_group}}/{{service_type}}/tasks/{{task_id}}`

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
  --task_id
    required    string    path    任务id
  --input_enable
    optional    boolean    query    是否返回输入信息，默认为false； 当前暂不支持该功能，后续扩展
```

## 请求示例

1. 执行 `hcloud OROAS ShowTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OROAS ShowTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_group": "value",
    "service_type": "value",
    "task_id": "value"
  },
  "query": {
    "input_enable": true
  }
}
```

```bash
hcloud OROAS ShowTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务编号
  status
    string    任务运行状态，暂考虑取值仅为 Running/Failed/Successed
  input_json
    object    如果提交任务使用了input_enable参数，并且创建任务使用的是json格式非文件方式，该值为输入的字符串; 对应数据结构参见创建任务时的结构体
  input_url
    string    如果提交任务使用了input_enable参数，并且创建任务使用的是文件方式，该值为OBS对应的文件绝对路径
  start_time
    string    开始时间（UTC）
  end_time
    string    结束时间（UTC）
  create_time
    string    创建时间（UTC）
  output_json
    object    任务处理结果，json格式；每个子服务该对象结构不同，框架层不解析具体key，运行态直接拷贝算法服务返回信息、
  output_url
    string    任务结果文件对应的绝对地址，具体值由租户OBS对应的待存储路径前缀和文件名组成，文件名服务端固定用task_id命名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2021-08-10T05:58:05Z",
  "end_time": "2021-08-10T05:58:05Z",
  "input_json": null,
  "input_url": null,
  "output_json": {},
  "output_url": "string",
  "start_time": "2021-08-10T05:58:05Z",
  "status": "Running",
  "task_id": "86cbefe9-2adc-4186-b11b-dd4e4aabc36d"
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
