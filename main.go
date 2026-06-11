package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	// Create a shutdown context.
	// When you press Ctrl+C, the controller stops cleanly.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Step 1: Find the current user's home folder.
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to get home directory: %v", err)
	}

	// Step 2: Build the path to kubeconfig.
	// On Windows:
	// C:\Users\<your-username>\.kube\config
	kubeconfigPath := filepath.Join(homeDir, ".kube", "config")

	// Step 3: Load Kubernetes cluster configuration.
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		log.Fatalf("Failed to load kubeconfig: %v", err)
	}

	// Step 4: Create Kubernetes API client.
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		log.Fatalf("Failed to create Kubernetes client: %v", err)
	}

	fmt.Println("Connected to Kubernetes cluster")
	fmt.Println("Watching Pod events across all namespaces...")

	// Step 5: Create shared informer factory.
	// The informer keeps a local cache of Kubernetes resources.
	// Every 30 seconds it performs a resync.
	factory := informers.NewSharedInformerFactory(
		clientset,
		30*time.Second,
	)

	// Step 6: Create Pod informer.
	podInformer := factory.Core().V1().Pods().Informer()

	// Step 7: Register handlers for Pod events.
	_, err = podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {
			pod, ok := obj.(*corev1.Pod)
			if !ok {
				log.Println("Received unexpected object during Pod creation")
				return
			}

			fmt.Printf(
				"[CREATED] Namespace: %s | Pod: %s | Phase: %s\n",
				pod.Namespace,
				pod.Name,
				pod.Status.Phase,
			)
		},

		UpdateFunc: func(oldObj, newObj interface{}) {
			oldPod, oldOK := oldObj.(*corev1.Pod)
			newPod, newOK := newObj.(*corev1.Pod)

			if !oldOK || !newOK {
				log.Println("Received unexpected object during Pod update")
				return
			}

			// Avoid printing unnecessary update events.
			// Print only when the Pod phase changes.
			if oldPod.Status.Phase == newPod.Status.Phase {
				return
			}

			fmt.Printf(
				"[UPDATED] Namespace: %s | Pod: %s | Old Phase: %s | New Phase: %s\n",
				newPod.Namespace,
				newPod.Name,
				oldPod.Status.Phase,
				newPod.Status.Phase,
			)
		},

		DeleteFunc: func(obj interface{}) {
			pod, ok := obj.(*corev1.Pod)

			// Sometimes the deleted object is wrapped in a tombstone.
			if !ok {
				tombstone, tombstoneOK := obj.(cache.DeletedFinalStateUnknown)
				if !tombstoneOK {
					log.Println("Received unexpected object during Pod deletion")
					return
				}

				pod, ok = tombstone.Obj.(*corev1.Pod)
				if !ok {
					log.Println("Deleted tombstone object is not a Pod")
					return
				}
			}

			fmt.Printf(
				"[DELETED] Namespace: %s | Pod: %s\n",
				pod.Namespace,
				pod.Name,
			)
		},
	})

	if err != nil {
		log.Fatalf("Failed to register Pod event handler: %v", err)
	}

	// Step 8: Start informer.
	factory.Start(ctx.Done())

	// Step 9: Wait until local cache is synced with Kubernetes API.
	if !cache.WaitForCacheSync(ctx.Done(), podInformer.HasSynced) {
		log.Fatal("Failed to sync informer cache")
	}

	fmt.Println("Informer cache synced successfully")
	fmt.Println("Controller is running. Press Ctrl+C to stop.")

	// Step 10: Keep controller alive until Ctrl+C.
	<-ctx.Done()

	fmt.Println("\nController stopped")
}