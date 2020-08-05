package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "testing"
)

func TestCommand(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--region=br-iaas-odin1",
        "--help",
    }

    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    command.help()

    serviceCmd = []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--region=br-iaas-odin1",
        "--help",
    }

    command, err = constructCommand(serviceCmd)
    assert.Nil(t, err)
    command.help()

    serviceCmd = []string{
        "hcloud",
        "ecs",
        "NovaListAvailabilityZones",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--region=br-iaas-odin1",
        "--project_id=123456",
    }

    command, err = constructCommand(serviceCmd)
    assert.Nil(t, err)

    inputParams := getCommandParams(serviceCmd)

    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    command.execute(ctx)
}

func TestPrintServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)
    err = printServiceOperations(services[0])
    assert.Nil(t, err)
}
