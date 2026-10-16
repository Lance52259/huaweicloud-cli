# UpdateNewNodeAutoAddSwitch

开启或关闭新增节点自动加入该Proxy。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/new-node-auto-add`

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
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
  --switch_status
    required    string    body    是否开启新增节点自动加入该Proxy。
    
    取值范围：
    - ON：开启。
    - OFF：关闭。
  --weight
    optional    integer    body    新增节点的读权重：
    
    - 新增节点自动加入为ON，取值为0~1000。
    - 新增节点自动加入为OFF，则可不输入读权重。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateNewNodeAutoAddSwitch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateNewNodeAutoAddSwitch --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "switch_status": "value",
    "weight": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateNewNodeAutoAddSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    开启或关闭新增节点自动加入该Proxy的操作结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
