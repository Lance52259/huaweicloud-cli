# UpdateIterationV4

更新Scrum项目迭代

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{project_id}}/iterations/{{iteration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --iteration_id
    required    integer    path    迭代id
  --begin_time
    required    string    body    开始时间，年-月-日
  --end_time
    required    string    body    结束时间，年-月-日
  --name
    required    string    body    标题
  --description
    optional    string    body    描述
  --over_type
    optional    string    body    迭代结束时，工作项的处理（close 所有的工作项关闭，empty 没有关闭的工作项 放在block里面），status更新为2时需要填写over_type
  --status
    optional    string    body    迭代的状态，0 未开始 <--> 1 进行中<--> 2 结束 <--> 1<-->0, 状态不能跨状态更改
```

## 请求示例

1. 执行 `hcloud ProjectMan UpdateIterationV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateIterationV4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_time": "value",
    "description": "value",
    "end_time": "value",
    "name": "value",
    "over_type": "value",
    "status": "value"
  },
  "path": {
    "iteration_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateIterationV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
