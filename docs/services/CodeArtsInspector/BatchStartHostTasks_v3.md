# BatchStartHostTasks

批量启动或取消主机漏洞扫描任务

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/hostscan/hosts/scan`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsInspector BatchStartHostTasks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsInspector BatchStartHostTasks/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "start",
    "hosts": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsInspector BatchStartHostTasks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
