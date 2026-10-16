# BatchDeleteDedicatedHostTags

批量删除指定专属主机标签。

标签管理服务（TMS）使用该接口批量删除专属主机的标签。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`POST 01 /v1.0/{{project_id}}/dedicated-host-tags/{{dedicated_host_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dedicated_host_id
    required    string    path    专属主机ID。
    
    可以从专属主机控制台查询，或者通过调用查询专属主机列表API获取。
  --action
    required    string    body    操作标识（仅支持小写）：create（创建），delete（删除）。
  --tags.[N].key
    required    string    body    键。
    长度不超过36个Unicode字符。
    不能为空。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
  --tags.[N].value
    required    string    body    值。
    长度不超过43个Unicode字符。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
```

## 请求示例

1. 执行 `hcloud DeH BatchDeleteDedicatedHostTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH BatchDeleteDedicatedHostTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "dedicated_host_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DeH BatchDeleteDedicatedHostTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
