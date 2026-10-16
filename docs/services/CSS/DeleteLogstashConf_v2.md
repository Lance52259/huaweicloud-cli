# DeleteLogstashConf

删除配置文件。

- 云服务：CSS（CSS）
- 接口版本：v2
- 请求方式：`POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定删除配置文件的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
  --name
    required    string    body    配置文件名称。
```

## 请求示例

```bash
hcloud CSS DeleteLogstashConf/v2 --cli-profile=profileName --project_id=value --cluster_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
