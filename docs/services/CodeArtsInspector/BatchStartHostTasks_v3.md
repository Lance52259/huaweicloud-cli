# BatchStartHostTasks

批量启动或取消主机漏洞扫描任务

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/hostscan/hosts/scan`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    body    对扫描任务的操作:
      * start - 启动
      * cancel - 取消
  --hosts.[N]
    optional    array<string>    body    主机ID
```

## 请求示例

1. 执行 `hcloud CodeArtsInspector BatchStartHostTasks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector BatchStartHostTasks/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "hosts": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsInspector BatchStartHostTasks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].scan_id
    string    扫描ID
  results.[N].host_id
    string    主机ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "host_id": "9a1cd36501a94a739db18a53ba07e35a",
      "scan_id": "473aca3eafab468198c23f36d540d112"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
