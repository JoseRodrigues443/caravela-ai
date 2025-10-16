// Add interactivity
document.querySelectorAll('.notification-item').forEach(item => {
  item.addEventListener('click', () => {
    console.log('Notification clicked');
  });
});

document.querySelectorAll('.btn').forEach(btn => {
  btn.addEventListener('click', (e) => {
    e.stopPropagation();
    console.log('Button clicked:', e.target.textContent);
  });
});

document.querySelector('.settings-btn')?.addEventListener('click', () => {
  console.log('Settings clicked');
});

document.querySelector('.refresh-btn')?.addEventListener('click', () => {
  console.log('Refresh clicked');
});

