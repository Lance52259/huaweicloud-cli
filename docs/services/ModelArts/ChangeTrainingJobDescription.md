# ChangeTrainingJobDescription

更新训练作业接口用于修改已存在的训练作业的描述、事件通知、作业优先级、允许被抢占等信息。
该接口适用于以下场景：当用户需要更新训练作业的描述、事件通知、作业优先级、允许被抢占等信息时，可以通过此接口进行修改。使用该接口的前提条件是训练作业已存在且用户具有相应的权限。更新操作完成后，训练作业的描述、事件通知、作业优先级、允许被抢占等信息将被更新。若训练作业不存在或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/training-jobs/{{training_job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --description
    optional    string    body    对训练作业的描述，默认为“NULL”，字符串的长度限制为[0, 256]。
  --endpoints.ssh.key_pair_names.[N]
    optional    array<string>    body    SSH密钥对名称，可以在云服务器控制台（ECS）“密钥对”页面创建和查看。
  --metadata.annotation.{*}
    optional    string    body    **参数解释**：训练作业高级功能配置。可选取值如下：
      - "jupyter-lab/enable": "true"（JupyterLab训练应用程序）
    **约束限制**：不涉及。
  --spec.notification.events.[N]
    optional    array<string>    body    **参数解释**：触发消息通知的训练事件。
    **约束限制**：枚举值：
    - JobStarted：作业开始
    - JobCompleted：作业结束
    - JobFailed：作业失败
    - JobTerminated：作业终止
    - JobRestarted：作业重启
    - JobHanged：作业卡死
    - JobPreempted：作业抢占
  --spec.notification.topic_urn
    optional    string    body    **参数解释**：消息通知服务中所选主题的URN唯一资源标识。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.schedule_policy.preemptible
    optional    boolean    body    **参数解释**：是否可以被抢占。
    **约束限制**：不涉及。
    **取值范围**：
    - true：可以被抢占
    - false：不可以被抢占
    
    **默认取值**：不涉及。
  --spec.schedule_policy.priority
    optional    integer    body    **参数解释**：训练作业优先级。
    **约束限制**：
    - 仅使用专属资源池训练时才支持设置训练作业优先级。
    - 作业优先级取值为1~3，默认优先级为1，最高优先级为3。
    默认用户权限可选择优先级1和2，配置了“设置作业为高优先级权限”的用户可选择优先级1~3。
    
    **取值范围**：1-3
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ChangeTrainingJobDescription --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ChangeTrainingJobDescription --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "endpoints": {
      "ssh": {
        "key_pair_names": [
          {}
        ]
      }
    },
    "metadata": {
      "annotation": {
        "{*}": "value"
      }
    },
    "spec": {
      "notification": {
        "events": [
          {}
        ],
        "topic_urn": "string"
      },
      "schedule_policy": {
        "preemptible": true,
        "priority": 1
      }
    }
  },
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ChangeTrainingJobDescription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
