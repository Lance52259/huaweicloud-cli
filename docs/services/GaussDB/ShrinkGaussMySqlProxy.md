# ShrinkGaussMySqlProxy

缩容数据库代理节点的数量。
DeC专属云账号暂不支持数据库代理。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/reduce`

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
  --node_num
    required    integer    body    数据库代理节点缩容操作需要减少的节点数。
    
    缩容的节点数的取值范围：1~30之间的整数。
    
    限制条件：该实例的数据库代理节点的总数量小于等于32，大于等于2。
  --node_ids.[N]
    optional    array<string>    body    **参数解释**：
    
    数据库代理节点的节点ID。
    
    获取方式请参见[查询数据库代理信息列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlProxyList.html)。
    
    **约束限制**：
    
    不传该字段，将随机删除代理节点；传入该字段，将删除指定ID的代理节点。
```

## 请求示例

1. 执行 `hcloud GaussDB ShrinkGaussMySqlProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShrinkGaussMySqlProxy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node_ids": [
      {}
    ],
    "node_num": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB ShrinkGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
