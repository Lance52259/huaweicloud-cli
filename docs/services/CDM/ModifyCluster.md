# ModifyCluster

修改CDM集群配置。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/cluster/modify/{{cluster_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    请求语言。
  --cluster_id
    required    string    path    集群ID
  --autoOff
    optional    boolean    body    自动关机。
  --autoRemind
    optional    boolean    body    消息通知。
  --email
    optional    string    body    邮箱地址，最多填写20个，以英文逗号分隔。
  --phoneNum
    optional    string    body    手机号码，最多填写20个，以英文逗号分隔。
  --scheduleBootOff
    optional    boolean    body    定时关机。
  --scheduleBootTime
    optional    string    body    定时开机。
  --scheduleOffTime
    optional    string    body    定时关机时间。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDM ModifyCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM ModifyCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "autoOff": false,
    "autoRemind": false,
    "email": "xxx@xxx.com",
    "phoneNum": "xxx",
    "scheduleBootOff": false,
    "scheduleBootTime": "00:00:00",
    "scheduleOffTime": "10:00:00"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDM ModifyCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
