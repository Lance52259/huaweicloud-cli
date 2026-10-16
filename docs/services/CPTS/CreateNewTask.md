# CreateNewTask

创建任务

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --case_id_list.[N]
    required    array<integer>    body    关联用例id列表
  --name
    required    string    body    任务名称
  --operate_mode
    required    integer    body    任务压测模式，0-时长模式；1-次数模式；2-混合模式；此处是兼容老版本遗留字段，填固定值2
  --parallel
    required    boolean    body    是否并行
  --project_id
    required    integer    body    工程id
  --enable_full_link
    optional    boolean    body    是否支持全链路压测
```

## 请求示例

1. 执行 `hcloud CPTS CreateNewTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS CreateNewTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "case_id_list": [
      {}
    ],
    "enable_full_link": true,
    "name": "value",
    "operate_mode": 1,
    "parallel": true,
    "project_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPTS CreateNewTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  task_id
    integer    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "task_id": 294574
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
