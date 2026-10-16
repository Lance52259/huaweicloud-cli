# DeleteBaremetalServer

删除裸金属服务器裸金属服务器物理机

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/baremetalservers/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --delete_publicip
    required    boolean    body    删除裸金属服务器时是否删除裸金属服务器绑定的弹性公网IP。如果选择不删除，则系统仅做解绑定操作，保留弹性公网IP资源。
    取值为true或false，默认为false。
    
    true：删除裸金属服务器时会同时删除绑定在裸金属服务器上的弹性公网IP。
    false：删除裸金属服务器时，仅解绑定在裸金属服务器上的弹性公网IP，不删除弹性公网IP。
  --servers.[N].id
    required    string    body    裸金属服务器ID。可以从裸金属服务器控制台查询，或者通过调用7.3.4-查询裸金属服务器列表（OpenStack原生）API获取。
  --delete_volume
    optional    boolean    body    删除裸金属服务器时是否删除裸金属服务器对应的数据盘。如果选择不删除，则系统仅做解绑定操作，保留数据盘资源。
    取值为false或true，默认为false。
    
    true：删除裸金属服务器时会同时删除挂载在裸金属服务器上的数据盘。
    false：删除裸金属服务器时，仅卸载裸金属服务器上挂载的数据盘，不删除该数据盘。
```

## 请求示例

```bash
hcloud BMS DeleteBaremetalServer --cli-profile=profileName --project_id=value --delete_publicip=true --servers.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e86bb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
