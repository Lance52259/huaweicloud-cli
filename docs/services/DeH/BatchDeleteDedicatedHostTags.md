# BatchDeleteDedicatedHostTags

批量删除指定专属主机标签。

标签管理服务（TMS）使用该接口批量删除专属主机的标签。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`POST 01 /v1.0/{{project_id}}/dedicated-host-tags/{{dedicated_host_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DeH BatchDeleteDedicatedHostTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH BatchDeleteDedicatedHostTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "dedicated_host_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DeH BatchDeleteDedicatedHostTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
