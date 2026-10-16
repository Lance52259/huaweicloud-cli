# ShowDedicatedHostTags

查询指定专属主机的标签信息。

标签管理服务（TMS）使用该接口查询指定专属主机的全部标签数据。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-host-tags/{{dedicated_host_id}}/tags`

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
```

## 请求示例

```bash
hcloud DeH ShowDedicatedHostTags --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    键。
    长度不超过36个Unicode字符。
    不能为空。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
  tags.[N].value
    string    值。
    长度不超过43个Unicode字符。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key-test",
      "value": "value-test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
