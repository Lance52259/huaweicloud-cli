# BatchResizeServers

批量变更云服务器规格

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/batch-resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resize.flavorRef
    required    string    body    flavor
  --resize.servers.[N].id
    required    string    body    云服务器ID。
  --resize.cpu_options.hw:cpu_threads
    optional    integer    body    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  --resize.mode
    optional    string    body    -
  --resize.promotion.id
    optional    string    body    -
  --resize.promotion.type
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud ECS BatchResizeServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS BatchResizeServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resize": {
      "cpu_options": {
        "hw:cpu_threads": 1
      },
      "flavorRef": "value",
      "mode": "value",
      "promotion": {
        "id": "value",
        "type": "value"
      },
      "servers": [
        {
          "id": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS BatchResizeServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    -
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
