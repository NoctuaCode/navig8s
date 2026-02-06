package service

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type KubeConfig struct {
	Clusters       []KubeClusters `yaml:"clusters"`
	Contexts       []KubeContexts `yaml:"contexts"`
	Users          []KubeUser     `yaml:"users"`
	CurrentContext string
	Kind           string
}

type KubeContexts struct {
	Context KubeContextDetail `yaml:"context"`
	Name    string            `yaml:"name"`
}

type KubeContextNameList struct {
	Name      string
	IsCurrent bool
}

type KubeContextDetail struct {
	Cluster   string `yaml:"cluster"`
	User      string `yaml:"user"`
	Namespace string `yaml:"namespace"`
}

type KubeClusters struct {
	Cluster KubeClusterDetail `yaml:"cluster"`
	Name    string            `yaml:"name"`
}

type KubeClusterDetail struct {
	CertificateAuthorityData string `yaml:"certificate-authority-data"`
	Server                   string `yaml:"server"`
}

type KubeUser struct {
	User KubeUserDetail `yaml:"user"`
	Name string         `yaml:"name"`
}

type KubeUserDetail struct {
	Token string `yaml:"token"`
}

func parseKubeConfig() (KubeConfig, error) {
	kubeConfig := KubeConfig{}

	kubeConfigPath, isSet := os.LookupEnv("KUBECONFIG")
	if !isSet {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("Enable to find Home Dir: %v", err)
			return kubeConfig, err
		}

		kubeConfigPath = strings.Join([]string{homeDir, ".kube", "config"}, "/")

		if _, err := os.Stat(kubeConfigPath); errors.Is(err, os.ErrNotExist) {
			fmt.Printf("The Kube config does not exist")
			return kubeConfig, err
		}
	}

	kubeConfigFile, err := os.ReadFile(kubeConfigPath)
	if err != nil {
		fmt.Printf("Enable to open the config file: %v", err)
		return kubeConfig, err
	}

	err = yaml.Unmarshal(kubeConfigFile, &kubeConfig)
	if err != nil {
		fmt.Printf("Unable to unmarshal the kube congig: %s", err)
		return kubeConfig, err
	}

	return kubeConfig, nil
}

func GetKubeContexts() ([]KubeContexts, string, error) {
	kubeConfig, err := parseKubeConfig()
	if err != nil {
		fmt.Printf("Enable to parse kube config: %v", err)
		return nil, "", err
	}
	return kubeConfig.Contexts, kubeConfig.CurrentContext, nil
}

func ListContextNames() ([]KubeContextNameList, error) {
	kubeContexts, currentKubeContext, err := GetKubeContexts()
	if err != nil {
		fmt.Printf("Enable to retrieve contexts: %v", err)
		return nil, err
	}
	contextsList := make([]KubeContextNameList, len(kubeContexts))

	for _, kubeContext := range kubeContexts {
		isCurrent := kubeContext.Name == currentKubeContext
		contextListData := KubeContextNameList{Name: kubeContext.Name, IsCurrent: isCurrent}
		contextsList = append(contextsList, contextListData)
	}

	return contextsList, nil
}
