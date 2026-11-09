# UpdateIterationV4

更新Scrum项目迭代

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{project_id}}/iterations/{{iteration_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UpdateIterationV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateIterationV4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "begin_time": "2020-07-12",
    "description": "合并region",
    "end_time": "2020-07-19",
    "name": "迭代1",
    "over_type": "close",
    "status": "2"
  },
  "path": {
    "iteration_id": 1,
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UpdateIterationV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
