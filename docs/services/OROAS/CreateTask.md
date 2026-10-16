# CreateTask

创建任务

- 云服务：OROAS（OROAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/oroas/{{service_group}}/{{service_type}}/tasks`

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
  --input_json
    required    object    body    任务输入信息，json格式；每个子服务该对象结构不同，框架层不解析具体key，运行态直接透传给子服务REST API处理（参数合法性校验 只能子服务镜像内进行；当前算法镜像提供单独校验接口和处理接口，后续待统一交互机制）
  --input_url
    optional    string    body    任务输入信息为文件格式，传入值为租户OBS对应的文件绝对路径；在请求信息大于12MB情形使用该参数，需用户在Console进行OBS委托授权方可使用（和input_json二选一），暂不开放该功能
  --output_url
    optional    string    body    任务输出信息为文件格式，传入值为租户OBS对应的待存储路径前缀（和input_url成对使用），文件名服务端固定用task_id命名；在响应信息大于12MB情形使用该参数，需用户在Console进行OBS委托授权方可使用，暂不开放该功能
```

## 请求示例

1. 执行 `hcloud OROAS CreateTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OROAS CreateTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "input_json": "value",
    "input_url": "value",
    "output_url": "value"
  },
  "path": {
    "project_id": "value",
    "service_group": "value",
    "service_type": "value"
  }
}
```

```bash
hcloud OROAS CreateTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  task_id
    string    任务编号
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "task_id": "86cbefe9-2adc-4186-b11b-dd4e4aabc36d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
