# UpdateCustomLine

修改自定义线路。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/customlines/{{line_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --line_id
    required    string    path    自定义线路ID。
  --description
    optional    string    body    自定义线路的描述信息。长度不超过255个字符。
  --ip_segments.[N]
    optional    array<string>    body    P地址段。  以“-”分隔，小IP地址在前，大IP地址在后。IP段之间不能有交叉。当只有一个IP时，填写IP1-IP1。 目前只支持IPV4。
  --name
    optional    string    body    解析线路名称。
```

## 请求示例

1. 执行 `hcloud DNS UpdateCustomLine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS UpdateCustomLine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "ip_segments": [
      {}
    ],
    "name": "value"
  },
  "path": {
    "line_id": "value"
  }
}
```

```bash
hcloud DNS UpdateCustomLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  line_id
    string    解析线路ID。
  name
    string    解析线路名称。
  ip_segments.[N]
    array<string>    IP地址段。
  created_at
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  updated_at
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ERROR：失败
  description
    string    自定义线路的描述信息。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created_at": "2019-04-10T12:03:17.827",
  "description": "1234",
  "ip_segments": [
    "1.1.1.1-1.1.1.1",
    "1.1.1.2-1.1.1.3"
  ],
  "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
  "name": "customline",
  "status": "PENDING_UPDATE",
  "updated_at": "2019-04-10T12:03:17.827"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
